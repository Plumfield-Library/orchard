package db

import (
	"context"
	"errors"
	"fmt"
	"time"
)

type FetchHoldsOptions struct {
	Patron  int64             `json:"patron_id"`
	Filters FetchHoldsFilters `json:"filters"`
}
type FetchHoldsFilters struct {
	Active  bool `json:"active"`
	Expired bool `json:"expired"`
}

var ErrMissingPatronID = errors.New("missing patron id")
var ErrUnableToFetchHolds = errors.New("unable to fetch holds")

func (d *DB) FetchHoldsForPatron(ctx context.Context, options FetchHoldsOptions) ([]Hold, error) {
	if options.Patron == 0 {
		return nil, ErrMissingPatronID
	}
	var holds []Hold
	q := d.conn.NewSelect().Model(&holds).Where("patron_id = ?", options.Patron)
	f := options.Filters
	now := time.Now().UTC()
	switch {
	case f.Active && !f.Expired:
		q = q.Where("h.expires_at > ?", now)
	case f.Expired && !f.Active:
		q = q.Where("h.expires_at <= ?", now)
	default:
		// both set, or neither: no time filter, return all of the patron's holds
	}
	q.Relation("Book")
	if err := q.Scan(ctx); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchHolds, err)
	}
	return holds, nil

}
