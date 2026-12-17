package api

import (
	"library-catalog/internals/db"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(client *db.DB) *chi.Mux {
	apiRouter := chi.NewRouter()
	apiRouter.Post("/public", func(w http.ResponseWriter, r *http.Request) {
		apiHandler(w, r, client)
	})
	return apiRouter
}
