package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Error returned when CreatePatron is unable to create a patron
var ErrUnableToCreatePatron = errors.New("unable to create patron")

// Error returned when FetchIDforEmail is unable to fetch the patron
var ErrUnableToFetchPatron = errors.New("unable to fetch patron")

// Error returned when UpdatePatron is unable to update the patron
var ErrUnableToUpdatePatron = errors.New("unable to update patron")

// Error returned when patron does not exist
var ErrPatronDoesNotExist = errors.New("patron does not exist")

func (d *DB) FetchPatronByEmail(ctx context.Context, email string) (*Patron, error) {
	var patron Patron
	err := d.conn.NewSelect().Model(&patron).Where(
		"email = ?", email,
	).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPatronDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err)
	}
	return &patron, nil
}

func (d *DB) CheckPatronAbilities(ctx context.Context, ID int64) (Error error, Checkout bool, PlaceHolds bool) {
	var patron = Patron{ID: ID}
	err := d.conn.NewSelect().Model(&patron).WherePK().Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, ErrPatronDoesNotExist), false, false
		}
		return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err), false, false
	}
	return nil, patron.CanCheckout, patron.CanPlaceHolds

}
