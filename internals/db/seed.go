package db

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
)

// Seed imports the sample Plumfield Library data used for development against
// Turso. The tables must already exist; db.Init (which calls CreateTables)
// takes care of that.
//
// Inserts use ON CONFLICT DO NOTHING, so running Seed again leaves existing
// rows untouched. Pass reset=true to delete the seeded tables first.
func Seed(ctx context.Context, d DB, reset bool) error {
	if reset {
		if err := resetSeedTables(ctx, d); err != nil {
			return err
		}
	}

	data := sampleSeedData()

	return d.conn.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// Parents before children so foreign keys stay satisfied even when
		// the server has foreign_keys enabled.
		inserts := []struct {
			name string
			dest any
		}{
			{"collections", &data.collections},
			{"tags", &data.tags},
			{"patrons", &data.patrons},
			{"books", &data.books},
			{"copies", &data.copies},
			{"tags_books", &data.tagBooks},
		}
		for _, insert := range inserts {
			if _, err := tx.NewInsert().Model(insert.dest).Ignore().Exec(ctx); err != nil {
				return fmt.Errorf("seed %s: %w", insert.name, err)
			}
		}
		return nil
	})
}

// resetSeedTables removes every row that Seed may write, children before
// parents. Tables that only exist to hold references (checkouts, holds, etc.)
// are cleared too, so the database is left in a clean seed state.
func resetSeedTables(ctx context.Context, d DB) error {
	tables := []string{
		"class_registration",
		"checkouts",
		"holds",
		"book_series",
		"tags_books",
		"branch_collections",
		"branch_patrons",
		"patron_collection",
		"copies",
		"books",
		"patrons",
		"classes",
		"series",
		"tags",
		"collections",
		"branches",
	}
	for _, table := range tables {
		if _, err := d.conn.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			return fmt.Errorf("reset %s: %w", table, err)
		}
	}
	return nil
}
