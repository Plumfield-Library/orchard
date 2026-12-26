package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Plumfield-Library/orchard/internals/types"
)

// Error returned when CreatePatron is unable to create a patron
var ErrUnableToCreatePatron = errors.New("unable to create patron")

// Error returned when FetchIDforEmail is unable to fetch the patron
var ErrUnableToFetchPatron = errors.New("unable to fetch patron")

// Error returned when UpdatePatron is unable to update the patron
var ErrUnableToUpdatePatron = errors.New("unable to update patron")

// Error returned when patron does not exist
var ErrPatronDoesNotExist = errors.New("patron does not exist")

var ErrMissingPermissions = errors.New("missing permissions")

type PatronStore struct {
	DB *DB
}

func (d *PatronStore) FetchUser(ctx context.Context, email string) (*types.Account, error) {
	var patron Patron
	err := d.DB.conn.NewSelect().Model(&patron).Where(
		"email = ?", email,
	).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrPatronDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err)
	}
	account := types.Account{
		FirstName: patron.FirstName,
		LastName:  patron.LastName,
		Email:     patron.Email,
		ID:        patron.ID,
		IsAdmin:   false,
		Patron: &types.PatronPermissions{
			Checkout: patron.CanCheckout,
			Holds:    patron.CanPlaceHolds,
		},
	}
	return &account, nil
}

func (d *PatronStore) CheckUserAbilities(ctx context.Context, account types.Account) (error, bool) {
	if account.Patron == nil {
		return ErrMissingPermissions, false
	}
	var patron = Patron{ID: account.ID}
	err := d.DB.conn.NewSelect().Model(&patron).WherePK().Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, ErrPatronDoesNotExist), false
		}
		return fmt.Errorf("%w: %w", ErrUnableToFetchPatron, err), false
	}
	var valid bool
	if patron.CanCheckout == account.Patron.Checkout {
		valid = true
	}
	if patron.CanPlaceHolds == account.Patron.Holds {
		valid = true
	}

	return nil, valid

}
