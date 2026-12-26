package auth

import (
	"context"

	"github.com/Plumfield-Library/orchard/internals/types"
)

type Auth interface {
	FetchUser(ctx context.Context, email string) (*types.Account, error)
	CheckUserAbilities(ctx context.Context, account types.Account) (error, bool)
}
