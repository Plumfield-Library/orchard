package dbclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"library-catalog/internals/db"

	_ "modernc.org/sqlite"
)

type DbClient struct {
	conn  *db.Queries
	sqlDB *sql.DB
}

func New() (*DbClient, error) {
	ctx := context.Background()
	conn, err := sql.Open("sqlite", ":memory:") //TODO: Add db url
	if err != nil {
		return nil, err
	}
	conn.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
	connection := db.New(conn)
	return &DbClient{
		conn:  connection,
		sqlDB: conn,
	}, nil
}

func (d *DbClient) Close() error {
	return d.sqlDB.Close()
}

// Patrons

// Error returned when CreatePatron is unable to create a patron
var ErrUnableToCreatePatron = errors.New("Unable to create patron")

// CreatePatron creates a new patron in the database.
//
// When sqlite errors out, CreatePatron will print the error and then return ErrUnableToCreatePatron
func (d *DbClient) CreatePatron(ctx context.Context, patron db.CreatePatronParams) error {
	patron.Email = strings.ToLower(strings.TrimSpace(patron.Email))
	_, err := d.conn.CreatePatron(ctx, patron)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnableToCreatePatron, err)
	}
	return nil
}

// Books

// Error Returned when CreateBook is unable to create a new book
var ErrUnableToCreateBook = errors.New("Unable to create book")

// CreateBook creates a new book in the database.
//
// When sqlite errors out, CreateBook will print the error and then return ErrUnableToCreateBook
func (d *DbClient) CreateBook(ctx context.Context, book db.CreateBookParams) (int64, error) {
	ID, err := d.conn.CreateBook(ctx, book)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnableToCreateBook, err)
	}
	return ID, nil

}

// Error returned when UpdateBook is unable to update a book
var ErrUnableToUpdateBook = errors.New("Unable to update book")

func (d *DbClient) UpdateBook(ctx context.Context, book db.UpdateBookParams) error {
	res, err := d.conn.UpdateBook(ctx, book)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnableToUpdateBook, err)
	}
	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnableToUpdateBook, err)
	}
	if count != 1 {
		fmt.Printf("Book does not exist: #%d", book.ID)
		return fmt.Errorf("%w: ID: %d", ErrBookDoesNotExist, book.ID)
	}
	return nil
}

// Copies

// Error returned when CreateCopy is unable to create a new copy
var ErrUnableToCreateCopy = errors.New("Unable to create copy")

// CreateCopy creates a new copy in the database
//
// When sqlite errors out, CreateCopy will print the error and then return ErrUnableToCreateCopy
func (d *DbClient) CreateCopy(ctx context.Context, copy db.CreateCopyParams) (int64, error) {
	ID, err := d.conn.CreateCopy(ctx, copy)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnableToCreateCopy, err)
	}
	return ID, nil
}

// Error returned when FetchCopies is unable to list copies for a given book
var ErrUnableToFetchCopies = errors.New("Unable to fetch copies")

// Error returned when book id does not match a real row
var ErrBookDoesNotExist = errors.New("Book does not exist")

// FetchCopies fetches all copies for a given book id and then returns a pointer to that array.
//
// If the book does not exist, FetchCopies will return ErrBookDoesNotExist.
//
// If sqlite errors out, FetchCopies will print the error and then return ErrUnableToFetchCopies
func (d *DbClient) FetchCopies(ctx context.Context, book int64) (*[]db.Copy, error) {
	copies, err := d.conn.ListCopiesForBook(ctx, book)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnableToFetchCopies, err)
	}
	return &copies, nil
}

// Error returned UpdateCopy is unable to update a given copy.
var ErrUnableToUpdateCopy = errors.New("Unable to update copy")

// Error returned when a given copy does not exist
var ErrCopyDoesNotExist = errors.New("Copy does not exist")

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
		return fmt.Errorf("%w: %v", ErrUnableToUpdateCopy, err)
	}
}

var ErrUnableToInventoryCopy = errors.New("Unable to inventory copy")

func (d *DbClient) InventoryCopy(ctx context.Context, copy db.InventoryCopyParams) (string, error) {

	timestamp, err := d.conn.InventoryCopy(ctx, copy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			fmt.Printf("Copy does not exist")
			return "", ErrCopyDoesNotExist
		}
		fmt.Printf("Unable to inventory copy: %s", err.Error())
		return "", ErrUnableToInventoryCopy
	}
	if timestamp.String == "" {
		return "", fmt.Errorf("%w: An unknown error has occurred", ErrUnableToInventoryCopy)
	}
	return timestamp.String, nil

}
