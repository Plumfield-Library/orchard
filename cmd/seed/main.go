// Command seed imports the Plumfield Library sample data into the configured
// Turso database.
//
// The database URL and token are read from .env through constants.Secrets, the
// same way the server connects. Tables are created if they do not exist.
//
// Usage:
//
//	go run ./cmd/seed            # insert any missing seed rows
package main

import (
	"context"
	"log"

	"github.com/Plumfield-Library/orchard/internals/constants"
	"github.com/Plumfield-Library/orchard/internals/db"

	"github.com/xavidop/mamori"
)

func Seed(cfg constants.Secrets, ctx context.Context) {
	client := db.Init(cfg)
	defer client.Close()

	if err := db.Seed(ctx, client); err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}

	log.Printf("seed data imported")
}

func main() {

	ctx := context.Background()
	constants.Init("config.json")
	cfg, err := mamori.Load[constants.Secrets](ctx)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}
	Seed(cfg, ctx)
}
