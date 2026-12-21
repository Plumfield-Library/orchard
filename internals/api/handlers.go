package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Plumfield-Library/orchard/internals/auth"
	"github.com/Plumfield-Library/orchard/internals/db"

	"golang.org/x/sync/errgroup"
)

func apiHandler(w http.ResponseWriter, r *http.Request, db *db.DB) {
	slog.Info("New request", "method", r.Method, "url", r.URL.Path)
	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Error("unable to parse body", "url", r.URL.Path, "err", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var resp Response
	g, ctx := errgroup.WithContext(r.Context())
	if req.Book != nil {
		g.Go(func() (err error) {
			resp.Book, err = handleBookRequest(req.Book, db, ctx)
			return
		})
	}
	if req.Collection != nil {
		g.Go(func() (err error) {
			resp.Collection, err = handleCollectionRequest(req.Collection, db, ctx)
			return
		})
	}
	if req.Tag != nil {
		g.Go(func() (err error) {
			resp.Tag, err = handleTagRequest(req.Tag, db, ctx)
			return
		})
	}
	if req.Hold != nil {
		g.Go(func() (err error) {
			patron, ok := auth.ClaimsFromContext(ctx)
			if !ok {
				return ErrUnauthorized
			}
			r := HoldsRequest{
				Filters: req.Hold.Filters,
				Patron:  patron.Patron.ID,
			}

			resp.Hold, err = handleHoldRequest(r, db, ctx)
			return
		})
	}
	if err := g.Wait(); err != nil {
		slog.Error("unable to process request", "url", r.URL.Path, "err", err)
		if errors.Is(err, ErrBadRequest) ||
			errors.Is(err, ErrMissingID) ||
			errors.Is(err, ErrMissingQuery) ||
			errors.Is(err, ErrMissingType) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, ErrNotImplemented) {
			http.Error(w, err.Error(), http.StatusNotImplemented)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(resp); err != nil {
		slog.Error("Error encoding json", "err", err)
		http.Error(w, "server error", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60")
	w.Write(buf.Bytes())

}
