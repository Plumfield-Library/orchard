package dbclient

import (
	"context"
	"errors"
	"fmt"
	"library-catalog/internals/db"
)

var ErrUnableToFetchHolds = errors.New("unable to fetch holds")

func (d *DbClient) FetchHoldsForBook(ctx context.Context, book int64) ([]db.Hold, error) {
	holds, err := d.conn.FetchActiveHoldsForBook(ctx, book)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchHolds, err)
	}
	return holds, nil
}
