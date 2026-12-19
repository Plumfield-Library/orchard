package db

import (
	"context"

	"github.com/uptrace/bun"
)

var ftsStatements = []string{
	`CREATE VIRTUAL TABLE IF NOT EXISTS books_fts USING fts5(
		title, authors,
		content='books', content_rowid='id',
		tokenize='porter unicode61 remove_diacritics 2'
	)`,
	`CREATE TRIGGER IF NOT EXISTS books_ai AFTER INSERT ON books BEGIN
		INSERT INTO books_fts(rowid, title, authors)
		VALUES (new.id, new.title, new.authors);
	END`,
	`CREATE TRIGGER IF NOT EXISTS books_ad AFTER DELETE ON books BEGIN
		INSERT INTO books_fts(books_fts, rowid, title, authors)
		VALUES ('delete', old.id, old.title, old.authors);
	END`,
	`CREATE TRIGGER IF NOT EXISTS books_au AFTER UPDATE ON books BEGIN
		INSERT INTO books_fts(books_fts, rowid, title, authors)
		VALUES ('delete', old.id, old.title, old.authors);
		INSERT INTO books_fts(rowid, title, authors)
		VALUES (new.id, new.title, new.authors);
	END`,
}

func ensureFTS(ctx context.Context, db *bun.DB) error {
	for _, s := range ftsStatements {
		if _, err := db.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
