package api

import "github.com/go-chi/chi/v5"

func Router() *chi.Mux {
	apiRouter := chi.NewRouter()
	apiRouter.Get("/collections/list", fetchCollections)
	apiRouter.Get("/books/list", fetchBooksByCollection)
	apiRouter.Get("/books/{id}", fetchBook)
	return apiRouter
}
