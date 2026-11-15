package api

import (
	"context"
	"encoding/json"
	"errors"
	"library-catalog/internals/constants"
	"library-catalog/internals/dbclient"
	"net/http"

	"github.com/metalblueberry/console"
)

type CollectionListResponse struct {
	Name    string `json:"name"`
	ID      int    `json:"id"`
	Lending bool   `json:"lending"`
}

func fetchCollections(w http.ResponseWriter, _ *http.Request) {
	ctx := context.Background()
	db, err := dbclient.New(constants.DatabaseURL)
	if err != nil {
		console.Error(err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()
	coll, err := db.FetchAllCollections(ctx)
	if err != nil {
		if errors.Is(err, dbclient.ErrNoCollectionsFound) {
			http.Error(w, "Unable to list collections", http.StatusNotFound)
			return
		}
		console.Error(err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return

	}
	if len(coll) < 1 {
		http.Error(w, "Unable to list collections", http.StatusNotFound)
		return
	}
	var collections []CollectionListResponse
	for _, c := range coll {
		itm := CollectionListResponse{Name: c.Name, ID: int(c.ID), Lending: c.Lending == 1}
		collections = append(collections, itm)

	}

	if err := json.NewEncoder(w).Encode(collections); err != nil {
		console.Error(err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
}
