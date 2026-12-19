package db

import "testing"

func TestFTS(t *testing.T) {
	db := newTestDB(t)
	if err := ensureFTS(t.Context(), db.conn); err != nil {
		t.Fatalf("returned non-nil error: %v", err)
	}
}
