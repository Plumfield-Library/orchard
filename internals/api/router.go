package api

import (
	"library-catalog/internals/db"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(client *db.DB) *chi.Mux {
	apiRouter := chi.NewRouter()
	apiRouter.Get("/collections/list", func(w http.ResponseWriter, r *http.Request) {
		fetchCollections(w, r, client)
	})
	apiRouter.Get("/books/list", func(w http.ResponseWriter, r *http.Request) {
		fetchBooksByCollection(w, r, client)
	})
	apiRouter.Get("/books/{id}", func(w http.ResponseWriter, r *http.Request) {
		fetchBook(w, r, client)
	})
	apiRouter.Get("/books/search", func(w http.ResponseWriter, r *http.Request) {
		searchBooks(w, r, client)
	})
	apiRouter.Get("/tags/{id}", func(w http.ResponseWriter, r *http.Request) {
		fetchTag(w, r, client)
	})
	apiRouter.Get("/tags/{id}/books", func(w http.ResponseWriter, r *http.Request) {
		fetchBooksByTag(w, r, client)
	})
	apiRouter.Post("/public", func(w http.ResponseWriter, r *http.Request) {
		apiHandler(w, r, client)
	})
	return apiRouter
}
