package api

import (
	"context"

	"github.com/Plumfield-Library/orchard/internals/db"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type MCPSearchBooksArgs struct {
	Query      string `json:"query" jsonschema:"The string to search for in the title and authors of the books. Matches each escaped token in the string via sql MATCH token1 OR token2 OR ..."`
	Tags       bool   `json:"tags,omitempty" jsonschema:"Set to true if you want book's tags included in the response"`
	Collection int    `json:"collection,omitempty" jsonschema:"The ID of the collection to filter by (optional)"`
	Offset     int    `json:"limit,omitempty" jsonschema:"What offset to return from. Defaults to 0 (optional)"`
}
type MCPBook struct {
	Title   string   `json:"title"`
	Authors *string  `json:"authors"`
	Tags    []string `json:"tags"`
}
type MCPSearchBooksResponse struct {
	Books        []MCPBook `json:"books"`
	TotalResults int64     `json:"total_results"`
}

func searchBooks(ctx context.Context, args MCPSearchBooksArgs, d *db.DB) (*mcp.CallToolResult, MCPSearchBooksResponse, error) {

	data, total, err := d.SearchBooks(ctx, db.SearchBooksOptions{
		Query:      args.Query,
		Collection: args.Collection,
		Offset:     int64(args.Offset),
	})
	var res []MCPBook = []MCPBook{}

	for _, b := range data {
		var tags []string = []string{}
		for _, t := range b.Tags {
			tags = append(tags, t.Name)
		}
		res = append(res, MCPBook{Title: b.Title, Authors: b.Authors, Tags: tags})
	}

	return nil, MCPSearchBooksResponse{Books: res, TotalResults: total}, err
}
func MCPHandler(d *db.DB) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "plumfield-library", Version: "0.1.0"}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "search_books",
		Description: "Full text search of the catalog covering titles and authors. Optional filtering by collection, optional loading of tags, and pageination support. To return the next 100 values, resend the query with the offset incremented by 100 + 1",
	},
		func(ctx context.Context, _ *mcp.CallToolRequest, args MCPSearchBooksArgs) (*mcp.CallToolResult, MCPSearchBooksResponse, error) {
			return searchBooks(ctx, args, d)
		},
	)
	return server
}
