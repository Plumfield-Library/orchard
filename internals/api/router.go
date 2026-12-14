package api

import (
	"library-catalog/internals/constants"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(cfg constants.Secrets) *chi.Mux {
	apiRouter := chi.NewRouter()
	apiRouter.Get("/collections/list", func(w http.ResponseWriter, r *http.Request) {
		fetchCollections(w, r, cfg)
	})
	apiRouter.Get("/books/list", func(w http.ResponseWriter, r *http.Request) {
		fetchBooksByCollection(w, r, cfg)
	})
	apiRouter.Get("/books/{id}", func(w http.ResponseWriter, r *http.Request) {
		fetchBook(w, r, cfg)
	})
	apiRouter.Get("/books/search", func(w http.ResponseWriter, r *http.Request) {
		searchBooks(w, r, cfg)
	})
	apiRouter.Get("/tags/{id}", func(w http.ResponseWriter, r *http.Request) {
		fetchTag(w, r, cfg)
	})
	apiRouter.Get("/tags/{id}/books", func(w http.ResponseWriter, r *http.Request) {
		fetchBooksByTag(w, r, cfg)
	})
	return apiRouter
}
