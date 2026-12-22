package db

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Plumfield-Library/orchard/internals/constants"

	"github.com/xavidop/mamori/secret"
)

func secrets() constants.Secrets {
	return constants.Secrets{
		TursoToken: secret.NewString("abc123"),
		TursoURL:   secret.NewString("http://127.0.0.1:8080"),
	}
}

func quoteIdent(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func wipeDB(t *testing.T, db *DB) {
	t.Helper()
	ctx := context.Background()

	// Collect first, then close the rows before opening a tx.
	rows, err := db.conn.QueryContext(ctx, `
		SELECT type, name FROM sqlite_master
		WHERE type IN ('table', 'view')
		  AND name NOT LIKE 'sqlite_%'
		  AND name NOT LIKE 'libsql_%'
		  AND name NOT LIKE '_litestream_%'
		ORDER BY CASE type WHEN 'view' THEN 0 ELSE 1 END`)
	if err != nil {
		t.Fatalf("wipe: list schema: %v", err)
	}
	type obj struct{ typ, name string }
	var objs []obj
	for rows.Next() {
		var o obj
		if err := rows.Scan(&o.typ, &o.name); err != nil {
			rows.Close()
			t.Fatalf("wipe: scan: %v", err)
		}
		objs = append(objs, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatalf("wipe: rows: %v", err)
	}

	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("wipe: begin: %v", err)
	}
	defer tx.Rollback()

	// Foreign keys are checked per-statement, so defer them to commit.
	// (PRAGMA foreign_keys=OFF is a no-op inside a transaction.)
	if _, err := tx.ExecContext(ctx, "PRAGMA defer_foreign_keys = ON"); err != nil {
		t.Fatalf("wipe: pragma: %v", err)
	}
	for _, o := range objs {
		stmt := fmt.Sprintf("DROP %s IF EXISTS %s", strings.ToUpper(o.typ), quoteIdent(o.name))
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("wipe: %s: %v", stmt, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("wipe: commit: %v", err)
	}
}

func newTestDB(t *testing.T) DB {
	t.Helper()
	if err := constants.Init("../../config.test.json"); err != nil {
		t.Fatalf("init: load config: %v", err)
	}
	dbOld := Init(secrets())
	wipeDB(t, &dbOld) // create a conn and then wipe
	db := Init(secrets())
	if err := Seed(context.Background(), db); err != nil {
		t.Fatalf("init: seed: %v", err)
	}
	t.Cleanup(func() {
		wipeDB(t, &db)
	})
	return db
}
