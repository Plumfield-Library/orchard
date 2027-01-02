package db

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/schema"
)

// Error Returned when CreateBook is unable to create a new book
var ErrUnableToCreateBook = errors.New("unable to create book")

// Error returned when book id does not match a real row
var ErrBookDoesNotExist = errors.New("book does not exist")

// Error returned when UpdateBook is unable to update a book
var ErrUnableToUpdateBook = errors.New("unable to update book")

var ErrUnabletoFetchBooks = errors.New("unable to fetch books")

var ErrUnableToSearchBooks = errors.New("unable to search books")

func sanitizeFTS(q string) string {
	fields := strings.Fields(q)
	if len(fields) == 0 {
		return ""
	}
	for i, f := range fields {
		fields[i] = `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
	}
	return strings.Join(fields, " OR ")
}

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

type FetchBooksOption struct {
	Offset     int64
	Collection int64
	Tags       bool
	FilterTags []int64
}

func (d *DB) FetchBooks(ctx context.Context, options FetchBooksOption) ([]Book, error) {
	var books []Book
	var err error
	q := d.conn.NewSelect().
		Model(&books).
		OrderBy("title", schema.OrderAsc).
		Limit(100).
		Offset(options.Offset)
	if options.Collection != 0 {
		q = q.Where("collection = ?", options.Collection)
	}
	if len(options.FilterTags) > 0 {
		q = q.Join("JOIN tags_books AS tb ON tb.book = b.id").
			Where("tb.tag in (?)", bun.List(options.FilterTags))
	}
	if options.Tags == true {
		q.Relation("Tags")
	}

	err = q.Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnabletoFetchBooks, err)
	}
	return books, nil
}

type FetchBookOptions struct {
	ID   int64
	Tags bool
}

func (d *DB) FetchBookById(ctx context.Context, options FetchBookOptions) (*Book, error) {
	var book Book = Book{ID: options.ID}
	q := d.conn.NewSelect().Model(&book).WherePK()
	if options.Tags {
		q = q.Relation("Tags")
	}
	err := q.Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnabletoFetchBooks, err)
	}
	return &book, nil
}

type SearchBooksOptions struct {
	Query      string
	Offset     int64
	Collection int
}

type FetchBooksByCNOptions struct {
	FetchBooksOption
	CallNumber string `json:"call_number"`
}

func (d *DB) fetchBooksByCNBase(ctx context.Context, options FetchBooksByCNOptions, withSep bool) ([]Book, error) {
	var books []Book
	var err error
	var like = options.CallNumber
	if withSep {
		like = options.CallNumber + ".%"
	}
	q := d.conn.NewSelect().Model(&books).Where("call_number LIKE ?", like)

	if options.Collection != 0 {
		q = q.Where("collection = ?", options.Collection)
	}
	if len(options.FilterTags) > 0 {
		q = q.Join("JOIN tags_books AS tb ON tb.book = b.id").
			Where("tb.tag in (?)", bun.List(options.FilterTags))
	}
	if options.Tags == true {
		q.Relation("Tags")
	}
	q = q.Limit(100).Offset(options.Offset).OrderBy("ID", bun.OrderAsc)
	err = q.Scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnabletoFetchBooks, err)
	}
	return books, nil
}

// FetchBooksByCN first tries to fetch the call number passed plus a trailing ".". If it returns no books, it then tries the exact call number
func (d *DB) FetchBooksByCN(ctx context.Context, options FetchBooksByCNOptions) ([]Book, error) {
	books, err := d.fetchBooksByCNBase(ctx, options, true)
	if err != nil {
		return nil, err
	}
	if len(books) != 0 {
		return books, nil
	}
	return d.fetchBooksByCNBase(ctx, options, false)
}
func (d *DB) SearchBooks(ctx context.Context, options SearchBooksOptions) ([]Book, int64, error) {
	q := sanitizeFTS(options.Query)
	if q == "" {
		return nil, 0, nil
	}

	var books []Book = []Book{}
	query := d.conn.NewSelect().
		Model(&books).
		Join("JOIN books_fts ON books_fts.rowid = b.id").
		Where("books_fts MATCH ?", q).
		OrderExpr("bm25(books_fts, 10.0, 5.0)").
		Limit(100).
		Offset(options.Offset)
	if options.Collection != 0 {
		query = query.Where("collection = ?", options.Collection)
	}
	total, err := query.
		ScanAndCount(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %w", ErrUnableToSearchBooks, err)
	}
	return books, total, nil
}
