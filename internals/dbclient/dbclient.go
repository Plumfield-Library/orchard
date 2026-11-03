package dbclient

import (
	"context"
	"database/sql"
	"library-catalog/internals/db"

	_ "modernc.org/sqlite"
)

type DbClient struct {
	conn  *db.Queries
	sqlDB *sql.DB
}

func New() (*DbClient, error) {
	ctx := context.Background()
	conn, err := sql.Open("sqlite", ":memory:") //TODO: Add db url
	if err != nil {
		return nil, err
	}
	conn.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
	connection := db.New(conn)
	return &DbClient{
		conn:  connection,
		sqlDB: conn,
	}, nil
}

func (d *DbClient) Close() error {
	return d.sqlDB.Close()
}
