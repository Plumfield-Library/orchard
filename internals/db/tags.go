package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/uptrace/bun"
)

type FetchBooksForTagsOptions struct {
	Tag        int64
	Offset     int64
	Collection int64
}

var ErrUnableToFetchTag = errors.New("unable to fetch tag")

func (d *DB) FetchBooksForTag(ctx context.Context, options FetchBooksForTagsOptions) (*[]Book, int64, error) {
	var books []Book
	q := d.conn.NewSelect().
		Model(&books).
		Join("JOIN tags_books AS tb ON tb.book = b.id").
		Where("tb.tag = ?", options.Tag).
		Limit(100).
		Offset(options.Offset).
		OrderBy("b.id", bun.OrderAsc)
	if options.Collection != 0 {
		q = q.Where("collection = ?", options.Collection)
	}
	total, err := q.
		ScanAndCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrUnabletoFetchBooks, err)
	}
	return &books, total, err

}

func (d *DB) FetchTag(ctx context.Context, id int64) (*Tag, error) {
	var tag Tag = Tag{ID: id}
	err := d.conn.NewSelect().Model(&tag).WherePK().Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchTag, err)
	}
	return &tag, nil
}
