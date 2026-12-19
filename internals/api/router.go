package api

import (
	"library-catalog/internals/auth"
	"library-catalog/internals/constants"
	"library-catalog/internals/db"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Router(client *db.DB, cfg constants.Secrets) *chi.Mux {
	apiRouter := chi.NewRouter()
	apiRouter.Use(auth.AuthContext(*client, cfg))
	apiRouter.Post("/public", func(w http.ResponseWriter, r *http.Request) {
		apiHandler(w, r, client)
	})
	return apiRouter
}
