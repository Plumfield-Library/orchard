package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/uptrace/bun/schema"
)

var ErrNoCollectionsFound = errors.New("no collections found")
var ErrUnableToFetchCollections = errors.New("unable to fetch collections")

func (d *DB) FetchAllCollections(ctx context.Context) ([]Collection, error) {
	var collections []Collection
	err := d.conn.NewSelect().Model(&collections).OrderBy("title", schema.OrderAsc).Scan(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", ErrUnableToFetchCollections, ErrNoCollectionsFound)
		}
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchCollections, err)

	}
	return collections, nil
}
