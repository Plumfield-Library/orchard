package db

import (
	"errors"
	"testing"
)

func TestFetchOneTag(t *testing.T) {
	tests := []struct {
		name     string
		id       int64
		err      error
		resultID int64
	}{
		{
			name:     "fetch existing tag",
			id:       1,
			err:      nil,
			resultID: 1,
		},
		{
			name:     "fetch mising tag",
			id:       999,
			err:      ErrUnableToFetchTag,
			resultID: 0,
		},
	}
	db := newTestDB(t)
	for _, tc := range tests {
		data, err := db.FetchTag(t.Context(), tc.id)
		if !errors.Is(err, tc.err) {
			t.Fatalf("unexpected error. expected: %v. got: %v", tc.err, err)

		}
		if data == nil {
			if tc.resultID != 0 {
				t.Fatalf("unexpected nil return. expected: %v. got: nil", tc.id)
			} else {
				return
			}
		}
		if data.ID != tc.id {
			t.Fatalf("unexpected id returned. expected: %v. got: %v", tc.id, data.ID)
		}
	}

}
