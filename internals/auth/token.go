package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Plumfield-Library/orchard/internals/constants"
	"github.com/Plumfield-Library/orchard/internals/db"
	"github.com/Plumfield-Library/orchard/internals/types"
	"github.com/golang-jwt/jwt/v5"
)

type EmailRequest struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

const issuer string = "plumfield-library-catalog-server"
const audience string = "plumfield-library-catalog"
const magiclink = "plumfield-magic-link"

const MagicLinkExpTime = 15 * time.Minute
const SessionExpTime = 30 * 24 * 60 * time.Minute

var ErrUnableToVerifyToken = errors.New("unable to verify token")
var ErrInvalidToken = errors.New("invalid token")
var ErrUnableToGenerateToken = errors.New("unable to generate token")
var ErrPatronLackingPermissions = errors.New("patron is lacking appropriate permissions")

func ValidateTokenString(tokenString string, secret []byte) (*types.CustomClaims, error) {

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithAllAudiences(audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(issuer),
	)
	token, err := parser.ParseWithClaims(tokenString, &types.CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*types.CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// IssueToken validates a magic link token (magicLinkToken), fetches the patron from the database, and then returns a session token

func IssueMagicLinkToken(email string, cfg constants.Secrets) (string, error) {
	token, err := GenerateMagicLinkToken(email, cfg.JWTtoken.RevealBytes())
	if err != nil {
		return "", err
	}
	return token, nil

}

// TODO: add UpdateCookie function to update sessions when a patron's auth level changes.

func ValidateToken(token string, auth Auth, cfg constants.Secrets) (*types.CustomClaims, error) {
	claims, err := ValidateTokenString(token, cfg.JWTtoken.RevealBytes())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}
	ctx := context.Background()
	err, valid := auth.CheckUserAbilities(ctx, claims.User)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}
	if !valid {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, ErrPatronLackingPermissions)
	}
	return claims, nil
}

func GenerateToken(a types.Account, secret []byte) (string, error) {
	now := time.Now()
	claims := types.CustomClaims{
		User: a,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(30 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{audience},
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func IssueToken(auth Auth, magicLinkToken string, conn db.DB, cfg constants.Secrets) (string, *types.Account, error) {
	claims, err := VerifyMagicLinkToken(magicLinkToken, cfg.JWTtoken.RevealBytes())

	if err != nil {
		return "", nil, err
	}

	ctx := context.Background()
	user, err := auth.FetchUser(ctx, claims.Email)

	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, db.ErrPatronDoesNotExist
	}

	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrUnableToGenerateToken, err)
	}
	if user == nil {
		return "", nil, db.ErrPatronDoesNotExist
	}
	token, err := GenerateToken(*user, cfg.JWTtoken.RevealBytes())

	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrUnableToGenerateToken, err)
	}

	return token, user, nil
}
