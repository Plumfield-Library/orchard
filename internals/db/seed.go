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
// rows untouched.
func Seed(ctx context.Context, d DB) error {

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
			{"holds", &data.holds},
			{"users", &data.admins},
		}
		for _, insert := range inserts {
			if _, err := tx.NewInsert().Model(insert.dest).Ignore().Exec(ctx); err != nil {
				return fmt.Errorf("seed %s: %w", insert.name, err)
			}
		}
		return nil
	})
}
