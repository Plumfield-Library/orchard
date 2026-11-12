package dbclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"library-catalog/internals/db"
	"strings"
)

// Error returned when CreatePatron is unable to create a patron
var ErrUnableToCreatePatron = errors.New("unable to create patron")

// Error returned when FetchIDforEmail is unable to fetch the patron
var ErrUnableToFetchPatron = errors.New("unable to fetch patron")

// Error returned when UpdatePatron is unable to update the patron
var ErrUnableToUpdatePatron = errors.New("unable to update patron")

// Error returned when patron does not exist
var ErrPatronDoesNotExist = errors.New("patron does not exist")

// CreatePatron creates a new patron in the database.
//
// When sqlite errors out, CreatePatron will print the error and then return ErrUnableToCreatePatron
func (d *DbClient) CreatePatron(ctx context.Context, patron db.CreatePatronParams) error {
	patron.Email = strings.ToLower(strings.TrimSpace(patron.Email))
	_, err := d.conn.CreatePatron(ctx, patron)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCreatePatron, err)
	}
	return nil
}

// FetchIDforEmail takes the patron's email and returns the matching rowid for the patron
func (d *DbClient) FetchIDforEmail(ctx context.Context, email string) (error, int) {
	email = strings.ToLower(strings.TrimSpace(email))
	patron, err := d.conn.GetPatronByEmail(ctx, email)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err), 0
	}
	return nil, int(patron.ID)

}

// FetchPatronByEmail takes the patron's email and returns the matching patron
func (d *DbClient) FetchPatronByEmail(ctx context.Context, email string) (*db.Patron, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	patron, err := d.conn.GetPatronByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPatronDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err)
	}
	return &patron, nil

}

// FetchPatronByEmail takes the patron's email and returns the matching patron
func (d *DbClient) FetchPatronByID(ctx context.Context, id int) (*db.Patron, error) {

	patron, err := d.conn.GetPatronByID(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPatronDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err)
	}
	return &patron, nil

}

// CheckPatronAbilites takes the patron's rowid and returns the patron's ability to checkout books and place holds.
func (d *DbClient) CheckPatronAbilities(ctx context.Context, ID int) (Error error, Checkout bool, PlaceHolds bool) {
	patron, err := d.conn.GetPatronByID(ctx, int64(ID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, ErrPatronDoesNotExist), false, false
		}
		return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err), false, false
	}
	return nil, patron.CanCheckout == 1, patron.CanPlaceHolds == 1

}

// UpdatePatron takes a variable number of fields and updates the patron accordingly.
//
// NOTE: This method does not allow setting a field to nil. Setting a field to nil just skips updating that field
func (d *DbClient) UpdatePatron(ctx context.Context, data db.UpdatePatronParams) error {
	patron, err := d.conn.UpdatePatron(ctx, data)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToUpdatePatron, err)
	}
	count, err := patron.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToUpdatePatron, err)
	}
	if count != 1 {
		return fmt.Errorf("%w: ID: %d", ErrPatronDoesNotExist, data.ID)
	}
	return nil
}
