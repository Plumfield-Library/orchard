package api

import (
	"context"

	"github.com/Plumfield-Library/orchard/internals/db"
)

type HoldsRequest struct {
	Patron  int64                `json:"-" tstype:"-"`
	Filters db.FetchHoldsFilters `json:"filters"`
}
type HoldsResonse struct {
	Holds []db.Hold `json:"holds"`
}

func handleHoldRequest(r HoldsRequest, d *db.DB, ctx context.Context) (*HoldsResonse, error) {
	request := db.FetchHoldsOptions{
		Patron:  r.Patron,
		Filters: r.Filters,
	}
	var holds HoldsResonse
	var err error
	holds.Holds, err = d.FetchHoldsForPatron(ctx, request)
	return &holds, err
}
