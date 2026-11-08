package dbclient

import (
	"context"
	"errors"
	"fmt"
	"library-catalog/internals/db"
)

// Error Returned when CreateBook is unable to create a new book
var ErrUnableToCreateBook = errors.New("unable to create book")

// Error returned when book id does not match a real row
var ErrBookDoesNotExist = errors.New("book does not exist")

// Error returned when UpdateBook is unable to update a book
var ErrUnableToUpdateBook = errors.New("unable to update book")

// CreateBook creates a new book in the database.
//
// When sqlite errors out, CreateBook will print the error and then return ErrUnableToCreateBook
func (d *DbClient) CreateBook(ctx context.Context, book db.CreateBookParams) (int64, error) {
	ID, err := d.conn.CreateBook(ctx, book)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnableToCreateBook, err)
	}
	return ID, nil

}

// UpdateBook takes a variable number of fields and updates the passed book record
//
// NOTE: This method does not allow setting a field to nil. Setting a field to nil just skips updating that field
func (d *DbClient) UpdateBook(ctx context.Context, book db.UpdateBookParams) error {
	res, err := d.conn.UpdateBook(ctx, book)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToUpdateBook, err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToUpdateBook, err)
	}
	if count != 1 {
		return fmt.Errorf("%w: ID: %d", ErrBookDoesNotExist, book.ID)
	}
	return nil
}

func (d *DbClient) CountCopiesForBook(ctx context.Context, book int64) (int, error) {
	count, err := d.conn.CountCopiesForBook(ctx, book)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnableToFetchCopies, err)
	}
	return int(count), nil
}
