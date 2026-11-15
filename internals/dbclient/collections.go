package dbclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"library-catalog/internals/db"
)

var ErrNoCollectionsFound = errors.New("no collections found")
var ErrUnableToFetchCollections = errors.New("unable to fetch collections")

func (d *DbClient) FetchAllCollections(ctx context.Context) ([]db.Collection, error) {
	collections, err := d.conn.FetchAllCollections(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %w", ErrUnableToFetchCollections, ErrNoCollectionsFound)
		}
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchCollections, err)

	}
	return collections, nil
}
