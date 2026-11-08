package dbclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"library-catalog/internals/db"
)

// Error returned when CreateCopy is unable to create a new copy
var ErrUnableToCreateCopy = errors.New("unable to create copy")

// Error returned when FetchCopies is unable to list copies for a given book
var ErrUnableToFetchCopies = errors.New("unable to fetch copies")

// Error returned UpdateCopy is unable to update a given copy.
var ErrUnableToUpdateCopy = errors.New("unable to update copy")

// Error returned when a given copy does not exist
var ErrCopyDoesNotExist = errors.New("copy does not exist")

var ErrUnableToInventoryCopy = errors.New("unable to inventory copy") //TODO Document

// CreateCopy creates a new copy in the database
//
// When sqlite errors out, CreateCopy will print the error and then return ErrUnableToCreateCopy
func (d *DbClient) CreateCopy(ctx context.Context, copy db.CreateCopyParams) (int64, error) {
	ID, err := d.conn.CreateCopy(ctx, copy)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnableToCreateCopy, err)
	}
	return ID, nil
}

// FetchCopies fetches all copies for a given book id and then returns a pointer to that array.
//
// If sqlite errors out, FetchCopies will print the error and then return ErrUnableToFetchCopies
func (d *DbClient) FetchCopies(ctx context.Context, book int64) ([]db.Copy, error) {
	copies, err := d.conn.ListCopiesForBook(ctx, book)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToFetchCopies, err)
	}
	return copies, nil
}

func (d *DbClient) FetchCopyByBarcode(ctx context.Context, barcode string) (db.Copy, error) {
	copy, err := d.conn.FetchCopyByBarcode(ctx, NewNullString(barcode))
	if err != nil {
		return db.Copy{}, fmt.Errorf("%w: %w", ErrUnableToFetchCopies, err)
	}
	return copy, nil
}

// UpdateCopy updates the Branch, Barcode, and Status of a given copy. To only update one field, pass the original values for the unaffected fields back through UpdateCopy.
//
// If the copy does not exist, ErrCopyDoesNotExist will be returned.
//
// If sqlite errors out, ErrUnableToUpdateCopy will be returned.
func (d *DbClient) UpdateCopy(ctx context.Context, data db.UpdateCopyParams) error {
	_, err := d.conn.UpdateCopy(ctx, data)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: id %d", ErrCopyDoesNotExist, data.ID)
	default:
		return fmt.Errorf("%w: %w", ErrUnableToUpdateCopy, err)
	}
}

func (d *DbClient) InventoryCopy(ctx context.Context, copy db.InventoryCopyParams) (string, error) {

	timestamp, err := d.conn.InventoryCopy(ctx, copy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%w: %w", ErrCopyDoesNotExist, ErrCopyDoesNotExist)
		}
		return "", fmt.Errorf("%w: %w", ErrUnableToInventoryCopy, err)
	}
	return timestamp, nil

}
