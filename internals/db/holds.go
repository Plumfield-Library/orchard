package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Plumfield-Library/orchard/internals/constants"
)

type FetchHoldsOptions struct {
	Patron  int64             `json:"patron_id"`
	Filters FetchHoldsFilters `json:"filters"`
}
type FetchHoldsFilters struct {
	State string `json:"state"`
}

var ErrMissingPatronID = errors.New("missing patron id")
var ErrInvalildOptions = errors.New("invalid options")
var ErrUnableToFetchHolds = errors.New("unable to fetch holds")
var ErrMissingBookId = errors.New("missing book id")
var ErrDuplicateEntry = errors.New("duplicate entry")

func (d *DB) FetchHoldsForPatron(ctx context.Context, options FetchHoldsOptions) ([]Hold, error) {
	if options.Patron == 0 {
		return nil, ErrMissingPatronID
	}
	var holds []Hold

	now := time.Now().UTC()
	q := d.conn.NewSelect().Model(&holds).Where("patron_id = ?", options.Patron)
	s := options.Filters.State
	switch s {
	case "active":
		q = q.Where("close_reason IS NULL").
			Where("expires_at > ?", now).
			Where("closed_at IS NULL")

	case "expired":
		q = q.Where("close_reason = ?", "expired")
	case "released":
		q = q.Where("close_reason = ?", "released")
	default:
		return nil, ErrInvalildOptions

	}
	fmt.Println(q.String())
	q.Relation("Book")
	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchHolds, err)
	}
	return holds, nil

}

type CreateHoldOptions struct {
	Patron int64 `json:"patron_id"`
	Book   int64 `json:"book_id"`
}

func (d *DB) CreateHold(ctx context.Context, options CreateHoldOptions) (int64, error) {
	if options.Patron == 0 {
		return 0, ErrMissingPatronID
	}
	if options.Book == 0 {
		return 0, ErrMissingBookId
	}
	var hold = Hold{
		BookID:    options.Book,
		PatronID:  options.Patron,
		PlacedAt:  time.Now(),
		ExpiresAt: time.Now().Add(time.Duration(constants.Get().HoldDuration) * 24 * time.Hour),
	}
	tx, err := d.conn.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if _, err := tx.NewUpdate().Model((*Hold)(nil)).
		Set("closed_at = expires_at").
		Set("close_reason = ?", "expired").
		Where("patron_id = ? AND book_id = ?", hold.PatronID, hold.BookID).
		Where("closed_at IS NULL AND expires_at <= ?", time.Now().UTC()).
		Exec(ctx); err != nil {
		return 0, err
	}

	res, err := tx.NewInsert().Model(&hold).
		On("CONFLICT (patron_id, book_id) WHERE closed_at IS NULL DO NOTHING").
		Returning("id").
		Exec(ctx)
	if err != nil {
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			return 0, ErrForeignKeyViolation
		}
		return 0, err
	}
	n, err := res.RowsAffected()

	if n == 0 {
		return 0, ErrDuplicateEntry
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return hold.ID, nil

}

func (d *DB) ReleaseHold(ctx context.Context, hold int64, patron int64) error {
	_, err := d.conn.NewUpdate().Model((*Hold)(nil)).
		Set("closed_at = ?", time.Now().UTC()).
		Set("close_reason = ?", "released").
		Where("id = ?", hold).
		Where("patron_id = ?", patron).
		Exec(ctx)

	return err

}
