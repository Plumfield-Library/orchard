package api

import (
	"context"
	"errors"

	"github.com/Plumfield-Library/orchard/internals/constants"
	"github.com/Plumfield-Library/orchard/internals/db"
)

type BookRequest struct {
	Type   *string             `json:"type"`
	BookId *int                `json:"book_id"`
	Filter *BookRequestFilters `json:"filter"`
	Query  *string             `json:"query"`
	Addons BookRequestAddons   `json:"addons"`
}
type BookRequestFilters struct {
	Collection int     `json:"collection"`
	Tags       []int64 `json:"tags"`
	Page       int     `json:"page"`
}
type BookRequestAddons struct {
	Tags bool `json:"tags"`
}

type BookResourceResponse struct {
	Book         *db.Book   `json:"book,omitempty"`
	BookList     *[]db.Book `json:"book_list,omitempty"`
	RowsReturned *int64     `json:"rows_returned,omitempty"`
}

var ErrMissingID = errors.New("missing id for resource")
var ErrMissingQuery = errors.New("missing query for request")

func handleBookRequest(r *BookRequest, d *db.DB, ctx context.Context) (*BookResourceResponse, error) {
	if r == nil {
		return nil, ErrBadRequest
	}
	if r.Type == nil {
		return nil, ErrMissingType
	}
	switch t := r.Type; *t {
	case "single":
		if r.BookId == nil {
			return nil, ErrMissingID
		}
		data, err := d.FetchBookById(ctx, db.FetchBookOptions{
			ID:   int64(*r.BookId),
			Tags: r.Addons.Tags,
		})
		return &BookResourceResponse{Book: data}, err
	case "list":
		var fetchOptions = db.FetchBooksOption{}
		if r.Filter != nil {
			fetchOptions = db.FetchBooksOption{
				Offset:     int64(constants.PageToOffset(r.Filter.Page)),
				Tags:       r.Addons.Tags,
				Collection: int64(r.Filter.Collection),
				FilterTags: r.Filter.Tags,
			}
		}
		data, err := d.FetchBooks(ctx, fetchOptions)
		return &BookResourceResponse{BookList: &data}, err
	case "query":
		if r.Query == nil || *r.Query == "" {
			return nil, ErrMissingQuery
		}
		var searchOptions = db.SearchBooksOptions{
			Query: *r.Query,
		}
		if r.Filter != nil {
			searchOptions = db.SearchBooksOptions{
				Query:      *r.Query,
				Offset:     int64(constants.PageToOffset(r.Filter.Page)),
				Collection: r.Filter.Collection,
				// TODO: add tag filtering to search
			}
		}
		data, rr, err := d.SearchBooks(ctx, searchOptions)
		return &BookResourceResponse{BookList: &data, RowsReturned: &rr}, err
	default:
		return nil, ErrBadRequest
	}
}
