package api

type Request struct {
	Book       *BookRequest       `json:"book"`
	Collection *CollectionRequest `json:"collection"`
}

type Response struct {
	Book       *BookResourceResponse       `json:"book_response,omitempty"`
	Collection *CollectionResourceResponse `json:"collection_response,omitempty"`
}
