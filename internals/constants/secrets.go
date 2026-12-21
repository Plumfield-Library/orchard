package constants

import (
	"github.com/xavidop/mamori/secret"
)

type Secrets struct {
	JWTtoken      secret.String `source:"env:JWT_TOKEN"`
	TursoToken    secret.String `source:"env:TURSO_TOKEN"`
	TursoURL      secret.String `source:"env:TURSO_URL"`
	GmailPassword secret.String `source:"env:GMAIL_PASSWORD"`
}
