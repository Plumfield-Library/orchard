package db

import (
	"errors"
	"testing"
)

func TestFetchingPatron(t *testing.T) {
	tests := []struct {
		name       string
		email      string
		err        error
		returnedID int64
	}{
		{
			name:       "fetch existing patron",
			email:      "masarikfamilymichael@gmail.com",
			err:        nil,
			returnedID: 1,
		}, {
			name:  "fetch fake patron",
			email: "test@example.com",
			err:   ErrPatronDoesNotExist,
		},
	}
	db := newTestDB(t)

	for _, tc := range tests {
		data, err := db.FetchPatronByEmail(t.Context(), tc.email)
		if !errors.Is(err, tc.err) {
			t.Fatalf("unexpected error. expected: %v. got: %v.", tc.err, err)
		}
		if data == nil {
			if tc.returnedID != 0 {
				t.Fatalf("unexpected nil return. expected: %v. got: nil", tc.err)
			} else {
				return
			}
		}
		if data.ID != tc.returnedID {
			t.Fatalf("unexpected id returned. expected: %v. got %v.", tc.returnedID, data.ID)
		}
	}
}

func TestGetPatronAbilites(t *testing.T) {
	tests := []struct {
		name      string
		id        int64
		err       error
		holds     bool
		checkouts bool
	}{
		{
			name:      "fetch abilites for existing patron",
			id:        1,
			err:       nil,
			holds:     true,
			checkouts: true,
		}, {
			name: "fetch abilites for fake patron",
			id:   999,
			err:  ErrPatronDoesNotExist,
		},
	}
	db := newTestDB(t)

	for _, tc := range tests {
		Error, Checkout, PlaceHolds := db.CheckPatronAbilities(t.Context(), tc.id)
		if !errors.Is(Error, tc.err) {
			t.Fatalf("unexpected error. expected: %v. got: %v.", tc.err, Error)
		}
		if Checkout != tc.checkouts {
			t.Fatalf("unexpected checkout ability. expected: %v. got: %v.", tc.checkouts, Checkout)
		}
		if PlaceHolds != tc.holds {
			t.Fatalf("unexpected holds ability. expected: %v. got: %v.", tc.holds, PlaceHolds)
		}
	}
}
