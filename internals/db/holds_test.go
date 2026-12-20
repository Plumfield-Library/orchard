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
			err:   nil,
			total: 0,
		},
		{
			name: "fetch expired holds",
			opts: FetchHoldsOptions{
				Patron: 1,
				Filters: FetchHoldsFilters{
					Expired: true,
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
					Active: true,
				},
			},
			err:   nil,
			total: 1,
		},
		{
			name: "fetch all holds",
			opts: FetchHoldsOptions{
				Patron: 1,
				Filters: FetchHoldsFilters{
					Active:  true,
					Expired: true,
				},
			},
			err:   nil,
			total: 2,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := db.FetchHoldsForPatron(t.Context(), tc.opts)
			if errors.Is(err, tc.err) != true {
				t.Fatalf("invalid result for error: expected %v got %v", err, tc.err)
			}
			if total := len(data); total != int(tc.total) {
				t.Fatalf("invalid result length: expected %v got %v", tc.total, total)
			}
		})

	}
}
