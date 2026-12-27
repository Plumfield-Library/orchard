package main

import (
	"context"
	"embed"
	"flag"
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

//go:generate pnpm --dir frontend build
//go:embed all:frontend/dist
var frontend embed.FS

//go:generate pnpm --dir admin build
//go:embed all:admin/dist
var admin embed.FS

func main() {
	dev := flag.Bool("dev", false, "starts with a throw-away dev sqld server")
	// Set global logger early so startup steps can emit structured logs.
	slog.SetDefault(slog.New(
		tint.NewTextHandler(os.Stderr, &tint.Options{
			Level:      slog.LevelDebug,
			TimeFormat: time.DateTime,
		}),
	))
	flag.Parse()

	slog.Info("Starting server...")

	slog.Info("Loading config", "file", "config.json")
	if err := constants.Init("config.json"); err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	slog.Info("Config loaded")

	slog.Info("Loading secrets...")
	cfg, err := mamori.Load[constants.Secrets](context.Background())
	if err != nil {
		log.Fatalf("failed to load secrets: %v", err)
	}
	slog.Info("Secrets loaded")
	if *dev == true {

		constants.Get().Dev = true

	}
	if constants.Get().Dev {
		slog.Info("Dev mode enabled")
	}
	r := chi.NewRouter()

	// ==== Middleware ====
	r.Use(middleware.StripSlashes)

	// ==== SPA handler ====
	slog.Info("Initializing SPA handler...")
	frontendHandler, err := spa.Handler(frontend, "frontend/dist", "index.html", true)
	if err != nil {
		log.Fatalf("failed to initialize frontend SPA handler: %v", err)
	}
	adminHandler, err := spa.Handler(admin, "admin/dist", "index.html", true)
	if err != nil {
		log.Fatalf("failed to initialize admin SPA handler: %v", err)
	}

	slog.Info("Initializing database...")
	client := db.Init(cfg)
	defer client.Close()
	slog.Info("Database ready")

	if constants.Get().Dev {
		if err := db.Seed(context.Background(), client); err != nil {
			log.Fatalf("failed to seed database")
		} else {
			slog.Info("Database seeded")
		}
	}

	slog.Info("Initializing auth routes...")
	r.Mount("/auth", auth.Router(cfg, &client))

	slog.Info("Initializing API routes...")
	r.Mount("/api", api.Router(&client, cfg))

	slog.Info("Initializing MCP handler...")
	mcpServer := api.MCPHandler(&client)
	mcpHandler := mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server { return mcpServer }, nil,
	)
	r.Handle("/mcp", mcpHandler)
	r.Mount("/", frontendHandler)
	adminFS := http.StripPrefix("/admin", adminHandler)
	r.Handle("/admin", adminFS)
	r.Handle("/admin/*", adminFS)
	slog.Info("SPA handlers ready")

	slog.Info("Server listening", "addr", ":8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
