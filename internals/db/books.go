package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/uptrace/bun/schema"
)

// Error Returned when CreateBook is unable to create a new book
var ErrUnableToCreateBook = errors.New("unable to create book")

// Error returned when book id does not match a real row
var ErrBookDoesNotExist = errors.New("book does not exist")

// Error returned when UpdateBook is unable to update a book
var ErrUnableToUpdateBook = errors.New("unable to update book")

var ErrUnabletoFetchBooks = errors.New("unable to fetch books")

func (d DB) CreateBook(ctx context.Context, book Book) (int64, error) {

	res, err := d.conn.NewInsert().Model(&book).Exec(ctx)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnableToCreateBook, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnableToCreateBook, err)
	}
	return id, nil

}

func (d *DB) FetchBooks(ctx context.Context, offset int64, collection int64) ([]Book, error) {
	var books []Book
	var err error
	if collection == 0 {
		err = d.conn.NewSelect().Model(&books).OrderBy("title", schema.OrderAsc).Offset(offset).Scan(ctx)
	} else {
		err = d.conn.NewSelect().Model(&books).Where("collection = ?", collection).OrderBy("title", schema.OrderAsc).Offset(offset).Scan(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnabletoFetchBooks, err)
	}
	return books, nil
}

func (d *DB) FetchBookById(ctx context.Context, id int64) (*Book, error) {
	var book Book = Book{ID: id}
	err := d.conn.NewSelect().Model(&book).WherePK().Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnabletoFetchBooks, err)
	}
	return &book, nil
}
