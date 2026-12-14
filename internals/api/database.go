package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"library-catalog/internals/db"

	"bytes"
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

func fetchCollections(w http.ResponseWriter, r *http.Request, client *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	ctx := context.Background()
	coll, err := client.FetchAllCollections(ctx)
	if err != nil {
		if errors.Is(err, db.ErrNoCollectionsFound) {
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

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(collections); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Write(buf.Bytes())
}

func fetchBooksByCollection(w http.ResponseWriter, r *http.Request, client *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	ctx := context.Background()
	offsetQuery := r.URL.Query().Get("offset")
	tagsQuery := r.URL.Query().Get("tags")

	var offset int
	var tags bool = false
	if tagsQuery == "true" {
		tags = true
	}

	if offsetQuery == "" {
		offset = 0
	} else {
		offsetValue, err := strconv.Atoi(offsetQuery)
		if err != nil {
			slog.Error("invalid value for `offset`", "err", err, "url", r.URL.Path)
			http.Error(w, "invalid value for `offset`", http.StatusBadRequest)
			return
		}
		offset = offsetValue
	}

	if q := r.URL.Query().Get("collection"); q != "" {
		v, err := strconv.Atoi(q)
		if err != nil {
			slog.Error("invalid value for `collection`", "err", err, "url", r.URL.Path)
			http.Error(w, "invalid value for `collection`", http.StatusBadRequest)
			return
		}
		books, err := client.FetchBooks(ctx, db.FetchBooksOption{Collection: int64(v), Offset: int64(offset) * 100, Tags: tags})
		if err != nil {
			slog.Error("Error fetching books", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}
		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(books); err != nil {
			slog.Error("Error encoding json", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Write(buf.Bytes())

	} else {
		books, err := client.FetchBooks(ctx, db.FetchBooksOption{Offset: int64(offset), Tags: tags})
		if err != nil {
			slog.Error("Error fetching books", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
			return
		}

		var buf bytes.Buffer
		if err := json.NewEncoder(&buf).Encode(books); err != nil {
			slog.Error("Error encoding json", "err", err)
			http.Error(w, "server error", http.StatusInternalServerError)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.Write(buf.Bytes())
	}

}

func fetchBook(w http.ResponseWriter, r *http.Request, client *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	tagsQuery := r.URL.Query().Get("tags")
	var tags bool = false
	if tagsQuery == "true" {
		tags = true
	}
	if err != nil {
		slog.Error("Invalid book id", "err", err, "url", r.URL.Path)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := context.Background()
	book, err := client.FetchBookById(ctx, db.FetchBookOptions{ID: id, Tags: tags})

	if errors.Is(err, sql.ErrNoRows) {
		slog.Error("Book does not exist", "err", err, "url", r.URL.Path)
		http.Error(w, "no book found for id", http.StatusNotFound)
		return
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(*book); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Write(buf.Bytes())

}

type SearchBooksResponse struct {
	Data  []db.Book `json:"data"`
	Total int64     `json:"total"`
}

func searchBooks(w http.ResponseWriter, r *http.Request, client *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	query := r.URL.Query().Get("q")
	offsetQuery := r.URL.Query().Get("page")
	offset, err := strconv.Atoi(offsetQuery)
	if err != nil {
		slog.Error("invalid value for `offset`", "err", err, "url", r.URL.Path)
		http.Error(w, "invalid value for `offset`", http.StatusBadRequest)
		return
	}
	collectionQuery := r.URL.Query().Get("collection")
	collection, err := strconv.Atoi(collectionQuery)
	if err != nil {
		slog.Error("invalid value for `collection`", "err", err, "url", r.URL.Path)
		http.Error(w, "invalid value for `collection`", http.StatusBadRequest)
		return
	}
	if query == "" {
		slog.Error("invalid value for `q")
		http.Error(w, "missing query", http.StatusBadRequest)
		return
	}
	books, total, err := client.SearchBooks(context.Background(), db.SearchBooksOptions{Query: query, Offset: int64(offset) * 100, Collection: collection})
	if err != nil {
		slog.Error("Error fetching books", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	data := SearchBooksResponse{
		Data:  books,
		Total: total,
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Write(buf.Bytes())
}

type FetchBooksByTagResponse struct {
	Data  *[]db.Book `json:"data"`
	Total int64      `json:"total"`
}

func fetchBooksByTag(w http.ResponseWriter, r *http.Request, client *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	offsetQuery, _ := strconv.ParseInt(r.URL.Query().Get("page"), 10, 64)
	collectionQuery, _ := strconv.ParseInt(r.URL.Query().Get("collection"), 10, 64)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Error("Invalid book id", "err", err, "url", r.URL.Path)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := context.Background()
	books, total, err := client.FetchBooksForTag(ctx, db.FetchBooksForTagsOptions{
		Offset:     offsetQuery,
		Tag:        id,
		Collection: collectionQuery,
	})

	data := FetchBooksByTagResponse{
		Data:  books,
		Total: total,
	}
	if err != nil {
		slog.Error("Error fetching books", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Write(buf.Bytes())
}

func fetchTag(w http.ResponseWriter, r *http.Request, client *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		slog.Error("Invalid tag id", "err", err, "url", r.URL.Path)
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	ctx := context.Background()
	data, err := client.FetchTag(ctx, id)
	if err != nil {
		slog.Error("Error fetching tags", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Write(buf.Bytes())
}
