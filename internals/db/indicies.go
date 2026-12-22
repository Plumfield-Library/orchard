package db

import (
	"context"

	"github.com/uptrace/bun"
)

func VerifyIndecies(d *bun.DB, ctx context.Context) error {
	tx, err := d.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec("CREATE UNIQUE INDEX IF NOT EXISTS holds_one_open ON holds (patron_id, book_id) WHERE closed_at IS NULL;"); err != nil {
		return err
	}
	return tx.Commit()
}
