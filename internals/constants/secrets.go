package constants

import (
	"github.com/xavidop/mamori/secret"
)

type Secrets struct {
	JWTtoken secret.String `source:"dotenv://.env#JWT_TOKEN"`
}
