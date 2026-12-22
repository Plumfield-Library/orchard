package api

import (
	"context"

	"github.com/Plumfield-Library/orchard/internals/db"
)

type CollectionRequest struct {
	List bool `json:"list"` // simple, room for expansion
}
type CollectionResourceResponse struct {
	List []db.Collection `json:"list,omitempty"`
}

func handleCollectionRequest(r *CollectionRequest, d *db.DB, ctx context.Context) (*CollectionResourceResponse, error) {
	if r.List {
		data, err := d.FetchAllCollections(ctx)
		if err != nil {
			return nil, err
		}
		return &CollectionResourceResponse{List: data}, nil
	}
	return &CollectionResourceResponse{}, nil
}
