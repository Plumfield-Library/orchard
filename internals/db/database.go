package db

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"log/slog"
	"time"

	"github.com/Plumfield-Library/orchard/internals/constants"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	turso "turso.tech/database/tursogo-serverless"
)

type DB struct {
	conn *bun.DB `tstype:"-"`
}

func Init(cfg constants.Secrets) DB {
	slog.Info("Opening database connection")
	// 1. Create a database/sql connector for remote HTTP queries

	var connector *turso.Connector
	if constants.Get().Dev {
		connector = turso.NewConnector("http://localhost:8081", "abc123")
	} else {
		connector = turso.NewConnector(cfg.TursoURL.Reveal(), cfg.TursoToken.Reveal())
	}
	sqldb := sql.OpenDB(connector)

	// 2. Wrap the *sql.DB instance with Bun's SQLite dialect
	db := bun.NewDB(sqldb, sqlitedialect.New())

	// 3. Verify the connection
	slog.Info("Pinging database")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		sqldb.Close()
		log.Fatalf("failed to connect to Turso: %v", err)
	}
	slog.Info("Database connection established")

	// 4. Register models and ensure schema
	slog.Info("Registering database models")
	RegisterModels(db)

	slog.Info("Ensuring database tables exist")
	if err := CreateTables(context.Background(), db); err != nil {
		log.Fatalf("failed to create tables: %v", err)
	}

	slog.Info("Ensuring FTS is initialized")
	if err := ensureFTS(context.Background(), db); err != nil {
		log.Fatalf("failed to initialize FTS: %v", err)
	}
	slog.Info("Ensuring indecies are initialized")
	if err := VerifyIndecies(db, ctx); err != nil {
		log.Fatalf("failed to initialize indecies: %v", err)
	}
	slog.Info("Database initialization complete")

	return DB{conn: db}
}
func (d *DB) Close() error {
	return d.conn.Close()
}

var ErrForeignKeyViolation = errors.New("foreign key constraint fail")
