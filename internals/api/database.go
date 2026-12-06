package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"library-catalog/internals/constants"
	"library-catalog/internals/dbclient"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type CollectionListResponse struct {
	Name    string `json:"name"`
	ID      int    `json:"id"`
	Lending bool   `json:"lending"`
}
type BookResponse struct {
	Title   string `json:"title"`
	Authors string `json:"authors"`
}

func fetchCollections(w http.ResponseWriter, r *http.Request) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	ctx := context.Background()
	db, err := dbclient.New(constants.DatabaseURL)
	if err != nil {
		slog.Error("Unable to initialize database", "err", err)
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}
	defer db.Close()
	coll, err := db.FetchAllCollections(ctx)
	if err != nil {
		if errors.Is(err, dbclient.ErrNoCollectionsFound) {
			slog.Error("Unable to list collections", "err", err)
			http.Error(w, "Unable to list collections", http.StatusNotFound)
			return
		}
		slog.Error("Database error", "err", err)
		http.Error(w, "Database error", http.StatusInternalServerError)

		return

	}
	if len(coll) < 1 {
		slog.Error("Unable to list collections", "err", "unknown")
		http.Error(w, "Unable to list collections", http.StatusNotFound)
		return
	}
	var collections []CollectionListResponse
	for _, c := range coll {
		itm := CollectionListResponse{Name: c.Name, ID: int(c.ID), Lending: c.Lending}
		collections = append(collections, itm)

	}

	if err := json.NewEncoder(w).Encode(collections); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
}

func fetchBooksByCollection(w http.ResponseWriter, r *http.Request) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	client, err := dbclient.New(constants.DatabaseURL)
	if err != nil {
		slog.Error("Unable to initialize database", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	ctx := context.Background()
	o := r.URL.Query().Get("offset")
	var offset int

	if o == "" {
		offset = 0
	} else {
		v, err := strconv.Atoi(o)
		if err != nil {
			slog.Error("invalid value for `offset`", "err", err, "url", r.URL.Path)
			http.Error(w, "invalid value for `offset`", http.StatusBadRequest)
			return
		}
		offset = v
	}

	if q := r.URL.Query().Get("collection"); q != "" {
		v, err := strconv.Atoi(q)
		if err != nil {
			slog.Error("invalid value for `collection`", "err", err, "url", r.URL.Path)
			http.Error(w, "invalid value for `collection`", http.StatusBadRequest)
			return
		}
		books, err := client.FetchBooksByCollection(ctx, int64(v), int64(offset))
		if err != nil {
			slog.Error("Error fetching books", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(books); err != nil {
			slog.Error("Error encoding json", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}

	} else {
		books, err := client.FetchBooks(ctx, int64(offset))
		if err != nil {
			slog.Error("Error fetching books", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		if err := json.NewEncoder(w).Encode(books); err != nil {
			slog.Error("Error encoding json", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}
	}

}

func fetchBook(w http.ResponseWriter, r *http.Request) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Error("Invalid book id", "err", err, "url", r.URL.Path)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	conn, err := dbclient.New(constants.DatabaseURL)
	if err != nil {
		slog.Error("Unable to initialize database", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	defer conn.Close()
	ctx := context.Background()
	book, err := conn.FetchBook(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		slog.Error("Book does not exist", "err", err, "url", r.URL.Path)
		http.Error(w, "no book found for id", http.StatusNotFound)
		return
	}
	if err := json.NewEncoder(w).Encode(*book); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}

}
