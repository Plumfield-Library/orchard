package api

import (
	"context"

	"github.com/Plumfield-Library/orchard/internals/db"
)

type TagRequest struct {
	Type  *string `json:"type"`
	TagID int     `json:"tag_id"`
}
type TagResouceResponse struct {
	Tag     *db.Tag   `json:"tag,omitempty"`
	TagList []*db.Tag `json:"tag_list,omitempty"`
}

func handleTagRequest(r *TagRequest, d *db.DB, ctx context.Context) (*TagResouceResponse, error) {
	if r == nil {
		return nil, ErrBadRequest
	}
	if r.Type == nil {
		return nil, ErrMissingType
	}
	switch t := r.Type; *t {
	case "list":
		return nil, ErrNotImplemented
	case "single":
		data, err := d.FetchTag(ctx, int64(r.TagID))
		return &TagResouceResponse{Tag: data}, err
	default:
		return nil, ErrBadRequest
	}

}
