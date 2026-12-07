package db

import (
	"context"
	"database/sql"
	"library-catalog/internals/constants"
	"log"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	turso "turso.tech/database/tursogo-serverless"
)

type DB struct {
	conn *bun.DB
}

func Init() DB {
	var cfg constants.Secrets

	// 1. Create a database/sql connector for remote HTTP queries
	connector := turso.NewConnector(cfg.TursoURL.Reveal(), cfg.TursoToken.Reveal())
	sqldb := sql.OpenDB(connector)

	// 2. Wrap the *sql.DB instance with Bun's SQLite dialect
	db := bun.NewDB(sqldb, sqlitedialect.New())

	// 3. Verify the connection
	if err := db.PingContext(context.Background()); err != nil {
		sqldb.Close()
		log.Fatalf("failed to connect to Turso: %v", err)
	}

	// 4. Register models
	RegisterModels(db)
	return DB{conn: db}
}
func (d *DB) Close() error {
	return d.conn.Close()
}
