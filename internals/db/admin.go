package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Plumfield-Library/orchard/internals/types"
)

type AdminStore struct {
	DB *DB
}

var ErrUserDoesNotExist = errors.New("user does not exist")
var ErrUnableToFetchUser = errors.New("unable to fetch user")

func (d *AdminStore) FetchUser(ctx context.Context, email string) (*types.Account, error) {
	var user User
	err := d.DB.conn.NewSelect().Model(&user).Where(
		"email = ?", email,
	).Scan(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserDoesNotExist
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchUser, err)
	}

	account := types.Account{
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Email:     user.Email,
		ID:        user.ID,
		IsAdmin:   true,
	}
	account.Admin = &user.Permissions
	return &account, nil
}

func (d *AdminStore) CheckUserAbilities(ctx context.Context, account types.Account) (error, bool) {
	if account.Admin == nil {
		return ErrMissingPermissions, false
	}
	var user = User{ID: account.ID}
	err := d.DB.conn.NewSelect().Model(&user).WherePK().Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %w", ErrUnableToFetchUser, ErrUserDoesNotExist), false
		}
		return fmt.Errorf("%w: %w", ErrUnableToFetchUser, err), false
	}
	var valid bool
	if user.Permissions == *account.Admin {
		valid = true
	}
	return nil, valid

}
