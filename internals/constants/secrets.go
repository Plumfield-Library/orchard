package constants

import (
	"github.com/xavidop/mamori/secret"
)

type Secrets struct {
	JWTtoken      secret.String `source:"dotenv://.env#JWT_TOKEN"`
	TursoToken    secret.String `source:"dotenv://.env#TURSO_TOKEN"`
	TursoURL      secret.String `source:"dotenv://.env#TURSO_URL"`
	GmailPassword secret.String `source:"dotenv://.env#GMAIL_PASSWORD"`
}
