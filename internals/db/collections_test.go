package db

import "testing"

func TestFetchAllCollections(t *testing.T) {
	db := newTestDB(t)
	data, err := db.FetchAllCollections(t.Context())
	if err != nil {
		t.Fatalf("expected no error. got: %v", err)
	}
	if c := len(data); c != 3 {
		t.Fatalf("expected 3 collections returned. got: %v", c)
	}

}
