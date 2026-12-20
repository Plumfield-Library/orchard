package api

import (
	"errors"
)

type Request struct {
	Book       *BookRequest       `json:"book"`
	Collection *CollectionRequest `json:"collection"`
	Tag        *TagRequest        `json:"tag"`
	Hold       *HoldsRequest      `json:"hold"`
}

type Response struct {
	Book       *BookResourceResponse       `json:"book_response,omitempty"`
	Collection *CollectionResourceResponse `json:"collection_response,omitempty"`
	Tag        *TagResouceResponse         `json:"tag_response,omitempty"`
	Hold       *HoldsResonse               `json:"hold_response,omitempty"`
}

var ErrMissingType = errors.New("missing type for request")
var ErrBadRequest = errors.New("bad request")
var ErrNotImplemented = errors.New("not implemented")
var ErrUnauthorized = errors.New("not authorized")
