package db

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Plumfield-Library/orchard/internals/types"
)

func TestFetchAdmin(t *testing.T) {
	db := newTestDB(t)
	store := &AdminStore{DB: &db}

	tests := []struct {
		name    string
		email   string
		err     error
		account *types.Account
	}{
		{
			name:  "fetch existing admin",
			email: "plumfieldlivinglibrary@gmail.com",
			err:   nil,
			account: &types.Account{
				ID:        1,
				FirstName: "Sara",
				LastName:  "Masarik",
				Email:     "plumfieldlivinglibrary@gmail.com",
				IsAdmin:   true,
				Admin: &types.AdminPermissions{
					WriteBooks:       true,
					WriteCollections: true,
					WritePatrons:     true,
					WriteSeries:      true,
					WriteTags:        true,
					WriteCheckouts:   true,
				},
			},
		},
		{
			name:  "fetch fake admin",
			email: "test@example.com",
			err:   ErrUserDoesNotExist,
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

func TestCheckAdminAbilities(t *testing.T) {
	db := newTestDB(t)
	store := &AdminStore{DB: &db}

	tests := []struct {
		name    string
		account types.Account
		err     error
		cause   error
		valid   bool
	}{
		{
			name: "missing admin permissions",
			account: types.Account{
				ID: 1,
			},
			err:   ErrMissingPermissions,
			valid: false,
		},
		{
			name: "permissions match database",
			account: types.Account{
				ID: 1,
				Admin: &types.AdminPermissions{
					WriteBooks:       true,
					WriteCollections: true,
					WritePatrons:     true,
					WriteSeries:      true,
					WriteTags:        true,
					WriteCheckouts:   true,
				},
			},
			err:   nil,
			valid: true,
		},
		{
			name: "no permissions match database",
			account: types.Account{
				ID:    1,
				Admin: &types.AdminPermissions{},
			},
			err:   nil,
			valid: false,
		},

		{
			name: "missing patron record",
			account: types.Account{
				ID:    999,
				Admin: &types.AdminPermissions{},
			},
			err:   ErrUnableToFetchUser,
			cause: ErrUserDoesNotExist,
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
