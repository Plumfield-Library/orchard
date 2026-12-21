package db

import (
	"context"
	"database/sql"
	"log"

	"github.com/Plumfield-Library/orchard/internals/constants"

	"time"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	turso "turso.tech/database/tursogo-serverless"
)

type DB struct {
	conn *bun.DB `tstype:"-"`
}

func Init(cfg constants.Secrets) DB {
	// 1. Create a database/sql connector for remote HTTP queries
	connector := turso.NewConnector(cfg.TursoURL.Reveal(), cfg.TursoToken.Reveal())
	sqldb := sql.OpenDB(connector)

	// 2. Wrap the *sql.DB instance with Bun's SQLite dialect
	db := bun.NewDB(sqldb, sqlitedialect.New())

	// 3. Verify the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		sqldb.Close()
		log.Fatalf("failed to connect to Turso: %v", err)
	}

	// 4. Register models
	RegisterModels(db)
	if err := CreateTables(context.Background(), db); err != nil {
		log.Fatal(err)
	}
	if err := ensureFTS(context.Background(), db); err != nil {
		log.Fatal(err)
	}
	return DB{conn: db}
}
func (d *DB) Close() error {
	return d.conn.Close()
}
