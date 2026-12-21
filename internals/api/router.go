package api

import (
	"net/http"

	"github.com/Plumfield-Library/orchard/internals/auth"
	"github.com/Plumfield-Library/orchard/internals/constants"
	"github.com/Plumfield-Library/orchard/internals/db"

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
