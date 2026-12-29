package api

import (
	"context"
	"errors"
	"slices"

	"github.com/Plumfield-Library/orchard/internals/db"
)

type HoldsRequest struct {
	Patron        int64                 `json:"-" tstype:"-"`
	Book          int64                 `json:"book_id,omitempty"`
	Hold          int64                 `json:"hold_id,omitempty"`
	Filters       *db.FetchHoldsFilters `json:"filters"`
	Type          string                `json:"type"`
	CanPlaceHolds bool                  `json:"-"`
}
type HoldsResonse struct {
	Holds  []db.Hold `json:"holds,omitempty"`
	HoldId int64     `json:"hold_id"`
}

var ErrInvalidType = errors.New("invalid type")
var ErrMissingFilters = errors.New("missing filters")
var options = []string{"fetch", "create", "release"}

func handleHoldRequest(r HoldsRequest, d *db.DB, ctx context.Context) (*HoldsResonse, error) {
	if !slices.Contains(options, r.Type) {
		return nil, ErrInvalidType
	}

	switch r.Type {
	case "fetch":

		var holds HoldsResonse
		var err error
		if r.Filters == nil {
			return nil, ErrMissingFilters
		}
		request := db.FetchHoldsOptions{
			Patron:  r.Patron,
			Filters: *r.Filters,
		}
		holds.Holds, err = d.FetchHoldsForPatron(ctx, request)
		return &holds, err

	case "create":
		if r.CanPlaceHolds == false {
			return nil, ErrUnauthorized
		}

		var err error

		holdId, err := d.CreateHold(ctx, db.CreateHoldOptions{
			Patron: r.Patron,
			Book:   r.Book,
		})
		return &HoldsResonse{HoldId: holdId}, err
	case "release":
		err := d.ReleaseHold(ctx, r.Hold, r.Patron)
		return nil, err
	default:
		return nil, nil
	}

}
