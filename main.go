package main

import (
	"context"
	"embed"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/Plumfield-Library/orchard/internals/api"
	"github.com/Plumfield-Library/orchard/internals/auth"
	"github.com/Plumfield-Library/orchard/internals/constants"
	"github.com/Plumfield-Library/orchard/internals/db"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/lmittmann/tint"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/raystack/salt/server/spa"
	"github.com/xavidop/mamori"
)

//go:embed all:frontend/dist
var content embed.FS

func main() {
	err := constants.Init()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	cfg, err := mamori.Load[constants.Secrets](context.Background())
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}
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
	r.Mount("/auth", auth.Router(cfg))
	client := db.Init(cfg)
	defer client.Close()
	r.Mount("/api", api.Router(&client, cfg))
	mcpServer := api.MCPHandler(&client)

	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server { return mcpServer }, nil,
	)
	r.Handle("/mcp", mcpHandler)
	slog.Info("Starting server", "port", "8080")
	http.ListenAndServe(":8080", r)
}
