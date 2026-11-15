package main

import (
	"embed"
	"library-catalog/internals/api"
	"library-catalog/internals/auth"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/raystack/salt/server/spa"
)

//go:embed all:frontend/dist
var content embed.FS

func main() {
	r := chi.NewRouter()

	// ==== Middleware ====
	r.Use(middleware.StripSlashes)

	// ==== SPA handler ====
	handler, err := spa.Handler(content, "frontend/dist", "index.html", true)
	if err != nil {
		log.Fatalf("failed to initialize SPA handler: %v", err)
	}

	r.Handle("/", handler)
	r.Mount("/auth", auth.Router())
	r.Mount("/api", api.Router())

	log.Println("Starting server on :8080")
	http.ListenAndServe(":8080", r)
}
