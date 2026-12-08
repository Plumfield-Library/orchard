// Command seed imports the Plumfield Library sample data into the configured
// Turso database.
//
// The database URL and token are read from .env through constants.Secrets, the
// same way the server connects. Tables are created if they do not exist.
//
// Usage:
//
//	go run ./cmd/seed            # insert any missing seed rows
//	go run ./cmd/seed -reset     # clear seeded tables first, then insert
package main

import (
	"context"
	"flag"
	"log"

	"library-catalog/internals/constants"
	"library-catalog/internals/db"

	"github.com/xavidop/mamori"
)

func main() {
	reset := flag.Bool("reset", false, "delete rows from all seeded tables before importing")
	flag.Parse()

	ctx := context.Background()
	cfg, err := mamori.Load[constants.Secrets](ctx)
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	client := db.Init(cfg)
	defer client.Close()

	if err := db.Seed(ctx, client, *reset); err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}

	log.Printf("seed data imported")
}
