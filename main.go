package main

import (
	"embed"
	"library-catalog/internals/api"
	"library-catalog/internals/auth"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lmittmann/tint"
	"github.com/raystack/salt/server/spa"
)

//go:embed all:frontend/dist
var content embed.FS

func main() {
	r := chi.NewRouter()
	w := os.Stderr

	// Set global logger with custom options
	slog.SetDefault(slog.New(
		tint.NewTextHandler(w, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.DateTime,
		}),
	))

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

	slog.Info("Starting server", "port", "8080")
	http.ListenAndServe(":8080", r)
}
