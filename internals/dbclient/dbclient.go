package dbclient

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"library-catalog/internals/db"

	_ "modernc.org/sqlite"
)

type DbClient struct {
	ctx  context.Context
	conn *db.Queries
}

type Book struct {
	Title       string
	Authors     string
	Description string
	BookReview  string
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
		ctx:  ctx,
		conn: connection,
	}, nil
}

// Patrons

// Error returned when CreatePatron is unable to create a patron
var ErrUnableToCreatePatron = errors.New("Unable to create patron")

// CreatePatron creates a new patron in the database.
//
// When sqlite errors out, CreatePatron will print the error and then return ErrUnableToCreatePatron
func (d *DbClient) CreatePatron(patron db.CreatePatronParams) error {
	_, err := d.conn.CreatePatron(d.ctx, patron)
	if err != nil {
		fmt.Printf("Error creating patron: %s\n", err.Error())
		return ErrUnableToCreatePatron
	}
	return nil
}

// Books

// Error Returned when CreateBook is unable to create a new book
var ErrUnableToCreateBook = errors.New("Unable to create book")

// CreateBook creates a new book in the database.
//
// When sqlite errors out, CreateBook will print the rror and then return ErrUnableToCreateBook
func (d *DbClient) CreateBook(book db.CreateBookParams) (int64, error) {
	ID, err := d.conn.CreateBook(d.ctx, book)
	if err != nil {
		fmt.Printf("Error creating book: %s\n", err.Error())
		return 0, ErrUnableToCreateBook

	}
	return ID, nil

}

// Copies

// Error returned when CreateCopy is unable to create a new copy
var ErrUnableToCreateCopy = errors.New("Unable to create copy")

// CreateCopy creates a new copy in the database
//
// When sqlite errors out, CreateCopy will print the error and then return ErrUnableToCreateCopy
func (d *DbClient) CreateCopy(copy db.CreateCopyParams) (int64, error) {
	ID, err := d.conn.CreateCopy(d.ctx, copy)
	if err != nil {
		fmt.Printf("Error creating copy: %s\n", err.Error())
		return 0, ErrUnableToCreateCopy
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
func (d *DbClient) FetchCopies(book int64) (*[]db.Copy, error) {

	// Check if book exists
	exists, err := d.conn.CheckIfBookExists(d.ctx, book)

	// Unknown error
	if err != nil {
		fmt.Printf("Error fetching copies: %s\n", err.Error())
		return nil, ErrUnableToCreateCopy
	}

	// Book does not exist
	if exists != true {
		fmt.Printf("Book %d does not exists\n", book)
	}

	// Now fetch copies since book exists
	copies, err := d.conn.ListCopiesForBook(d.ctx, book)

	// Unknown error
	if err != nil {
		fmt.Printf("Error fetching copies: %s\n", err.Error())
		return nil, ErrUnableToCreateCopy
	}

	// Return pointer, don't copy array
	return &copies, nil
}

// Error returned UpdateCopy is unable to update a given copy.
var ErrUnableToUpdateCopy = errors.New("Unable to update copy")

// Error returned when a given copy does not exist
var ErrCopyDoesNotExist = errors.New("Copy does not exist")

// UpdateCopy updates the Branch, Barcode, and Status of a given copy. To only update one field, pass the original values for the uneffected fields back through UpdateCopy.
//
// If the copy does not exist, ErrCopyDoesNotExist will be returned.
//
// If sqlite errors out, ErrUnableToUpdateCopy will be returned.
func (d *DbClient) UpdateCopy(data db.UpdateCopyParams) error {
	res, err := d.conn.UpdateCopy(d.ctx, data)
	if err != nil {
		fmt.Printf("Error updating copy: %s\n", err.Error())
		return ErrUnableToUpdateCopy
	}
	// Check if any rows where touched
	effect, _ := res.RowsAffected()
	if effect < 1 {

		// Error out if d.conn.UpdateCopy does not touch any rows because the copy must not exist.
		fmt.Printf("Copy %d does not exist\n", data.ID)
		return ErrCopyDoesNotExist
	}
	return nil
}
