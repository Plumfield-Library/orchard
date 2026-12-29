package db

import (
	"errors"
	"testing"
)

func TestFetchHoldsForPatron(t *testing.T) {
	db := newTestDB(t)
	tests := []struct {
		name  string
		opts  FetchHoldsOptions
		err   error
		total int64
	}{
		{
			name: "fetch holds without filters",
			opts: FetchHoldsOptions{
				Patron: 1,
			},
			err:   ErrInvalildOptions,
			total: 0,
		},
		{
			name: "fetch expired holds",
			opts: FetchHoldsOptions{
				Patron: 1,
				Filters: FetchHoldsFilters{
					State: "expired",
				},
			},
			err:   nil,
			total: 1,
		},
		{
			name: "fetch active holds",
			opts: FetchHoldsOptions{
				Patron: 1,
				Filters: FetchHoldsFilters{
					State: "active",
				},
			},
			err:   nil,
			total: 1,
		},
		{
			name: "fetch released holds",
			opts: FetchHoldsOptions{
				Patron: 1,
				Filters: FetchHoldsFilters{
					State: "released",
				},
			},
			err:   nil,
			total: 1,
		},
		{
			name: "invalid filter",
			opts: FetchHoldsOptions{
				Patron: 1,
				Filters: FetchHoldsFilters{
					State: "abc",
				},
			},
			err:   ErrInvalildOptions,
			total: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := db.FetchHoldsForPatron(t.Context(), tc.opts)
			if errors.Is(err, tc.err) != true {
				t.Fatalf("invalid result for error: expected %v got %v", tc.err, err)
			}
			if total := len(data); total != int(tc.total) {
				t.Fatalf("invalid result length: expected %v got %v", tc.total, total)
			}
		})

	}
}

func TestCreateHold(t *testing.T) {
	tests := []struct {
		name    string // description of this test case
		options CreateHoldOptions
		id      int64
		err     error
		runs    int
	}{
		{
			name: "create single hold for existing patron",
			options: CreateHoldOptions{
				Patron: 1,
				Book:   5,
			},
			id:  4,
			err: nil,
		},
		{
			name: "create single hold for missing patron",
			options: CreateHoldOptions{
				Patron: 999,
				Book:   1,
			},
			id:  0,
			err: ErrForeignKeyViolation,
		},
		{
			name: "create single hold for missing book",
			options: CreateHoldOptions{
				Patron: 1,
				Book:   999,
			},
			id:  0,
			err: ErrForeignKeyViolation,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := newTestDB(t)
			id, err := db.CreateHold(t.Context(), tt.options)
			if id != tt.id {
				t.Logf("invalid id. expected %v. got %v", tt.id, id)
				t.Fail()
			}
			if err != tt.err {
				t.Logf("invalid error. expected %v. got %v", tt.err, err)
				t.Fail()
			}
		})
	}
}

func TestDuplicateHolds(t *testing.T) {
	db := newTestDB(t)
	if _, err := db.CreateHold(t.Context(), CreateHoldOptions{
		Patron: 1,
		Book:   3,
	}); err != nil {
		if !errors.Is(err, ErrDuplicateEntry) {
			t.Fatalf("invalid error. expected %v. got %v", ErrDuplicateEntry, err)
		}
		return
	} else {
		t.Fatalf("failed to error out on duplicate submission")
	}
}
