package db

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Plumfield-Library/orchard/internals/types"
)

func TestFetchUser(t *testing.T) {
	db := newTestDB(t)
	store := &PatronStore{DB: &db}

	tests := []struct {
		name    string
		email   string
		err     error
		account *types.Account
	}{
		{
			name:  "fetch existing patron",
			email: "masarikfamilymichael@gmail.com",
			err:   nil,
			account: &types.Account{
				ID:        1,
				FirstName: "Michael",
				LastName:  "Masarik",
				Email:     "masarikfamilymichael@gmail.com",
				IsAdmin:   false,
				Patron: &types.PatronPermissions{
					Checkout: true,
					Holds:    true,
				},
			},
		},
		{
			name:  "fetch fake patron",
			email: "test@example.com",
			err:   ErrPatronDoesNotExist,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := store.FetchUser(t.Context(), tc.email)
			if !errors.Is(err, tc.err) {
				t.Fatalf("unexpected error. expected: %v. got: %v.", tc.err, err)
			}
			if !reflect.DeepEqual(got, tc.account) {
				t.Fatalf("unexpected account. expected: %+v. got: %+v.", tc.account, got)
			}
		})
	}
}

func TestCheckUserAbilities(t *testing.T) {
	db := newTestDB(t)
	store := &PatronStore{DB: &db}

	tests := []struct {
		name    string
		account types.Account
		err     error
		cause   error
		valid   bool
	}{
		{
			name: "missing patron permissions",
			account: types.Account{
				ID: 1,
			},
			err:   ErrMissingPermissions,
			valid: false,
		},
		{
			name: "permissions match database",
			account: types.Account{
				ID:     1,
				Patron: &types.PatronPermissions{Checkout: true, Holds: true},
			},
			err:   nil,
			valid: true,
		},
		{
			name: "no permissions match database",
			account: types.Account{
				ID:     1,
				Patron: &types.PatronPermissions{Checkout: false, Holds: false},
			},
			err:   nil,
			valid: false,
		},
		{
			name: "only checkout permission matches database",
			account: types.Account{
				ID:     1,
				Patron: &types.PatronPermissions{Checkout: true, Holds: false},
			},
			err:   nil,
			valid: false,
		},
		{
			name: "only holds permission matches database",
			account: types.Account{
				ID:     1,
				Patron: &types.PatronPermissions{Checkout: false, Holds: true},
			},
			err:   nil,
			valid: false,
		},
		{
			name: "missing patron record",
			account: types.Account{
				ID:     999,
				Patron: &types.PatronPermissions{Checkout: true, Holds: true},
			},
			err:   ErrUnableToFetchPatron,
			cause: ErrPatronDoesNotExist,
			valid: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err, valid := store.CheckUserAbilities(t.Context(), tc.account)
			if !errors.Is(err, tc.err) {
				t.Fatalf("unexpected error. expected: %v. got: %v.", tc.err, err)
			}
			if tc.cause != nil && !errors.Is(err, tc.cause) {
				t.Fatalf("unexpected error cause. expected: %v. got: %v.", tc.cause, err)
			}
			if valid != tc.valid {
				t.Fatalf("unexpected validity. expected: %v. got: %v.", tc.valid, valid)
			}
		})
	}
}
