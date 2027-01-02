package db

import (
	"context"
	"errors"
	"testing"
)

func TestSelectingRealBook(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	got, err := db.FetchBookById(ctx, FetchBookOptions{
		ID: 1,
	})
	if err != nil {
		t.Fatalf("SELECT failed with: %v", err)
	}
	if got.Title != "Little Women" {
		t.Fatalf("SELECT failed. Expected 'Little Women' got '%s'", got.Title)
	}

}
func TestSelectingFakeBook(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	got, err := db.FetchBookById(ctx, FetchBookOptions{
		ID: 999,
	})
	if err == nil {
		t.Fatal("SELECT failed to return error on missing book")
	}
	if got != nil {
		t.Fatalf("SELECT failed. Expected nil got 'book: %v'", got.ID)
	}

}

func TestFetchingAllBooks(t *testing.T) {
	db := newTestDB(t)
	tests := []struct {
		name   string
		opts   FetchBooksOption
		err    error
		result int64
	}{
		{
			name:   "fetch all books",
			err:    nil,
			result: 9,
		},
		{
			name:   "fetch all books for collection #1",
			err:    nil,
			result: 5,
			opts: FetchBooksOption{
				Collection: 1,
			},
		},
		{
			name:   "fetch books for fake collection",
			err:    nil,
			result: 0,
			opts: FetchBooksOption{
				Collection: 999,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := db.FetchBooks(t.Context(), tc.opts)
			if errors.Is(err, tc.err) != true {
				t.Fatalf("invalid result for error: expected %v got %v", err, tc.err)
			}
			if total := len(data); total != int(tc.result) {
				t.Fatalf("invalid result length: expected %v got %v", tc.result, total)
			}
		})

	}
}

func TestFetchBooksWithCallNumbers(t *testing.T) {
	db := newTestDB(t)
	tests := []struct {
		name   string
		opts   FetchBooksByCNOptions
		result int64
	}{
		{
			name: "fetch all for full call number",
			opts: FetchBooksByCNOptions{
				CallNumber: "C.5",
			},
			result: 1,
		},
		{
			name: "fetch for partial call number",
			opts: FetchBooksByCNOptions{
				CallNumber: "SHIRE",
			},
			result: 2,
		},
		{
			name: "fetch for partial call numbern with only one result",
			opts: FetchBooksByCNOptions{
				CallNumber: "SHIRE.C",
			},
			result: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := db.FetchBooksByCN(t.Context(), tc.opts)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)

			}
			if total := len(data); total != int(tc.result) {
				t.Fatalf("invalid result length: expected %v got %v", tc.result, total)
			}
		})

	}

}
