package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"library-catalog/internals/dbclient"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"github.com/metalblueberry/console"
)

type Patron struct {
	UserID        int    `json:"user_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
	CanCheckout   bool   `json:"can_checkout"`
	CanPlaceHolds bool   `json:"can_place_holds"`
}
type EmailRequest struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

type CustomClaims struct {
	Patron
	jwt.RegisteredClaims
}

const issuer string = "plumfield-library-catalog-server"
const audience string = "plumfield-library-catalog"
const magiclink = "plumfield-magic-link"
const secretEnvKey = "JWT_TOKEN"

const MagicLinkExpTime = 15 * time.Minute
const SessionExpTime = 30 * 24 * 60 * time.Minute

var ErrUnableToVerifyToken = errors.New("unable to verify token")
var ErrInvalidToken = errors.New("invalid token")
var ErrUnableToGenerateToken = errors.New("unable to generate token")
var ErrPatronLackingPermissions = errors.New("patron is lacking appropriate permissions")

func GenerateMagicLinkToken(email string, secret []byte) (string, error) {
	now := time.Now()
	claims := EmailRequest{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(MagicLinkExpTime)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    issuer,
			Audience:  jwt.ClaimStrings{magiclink},
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}
func VerifyMagicLinkToken(tokenString string) (*EmailRequest, error) {
	err := godotenv.Load()

	if err != nil {
		console.Error("Unable to load .env")
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}

	secret := []byte(os.Getenv(secretEnvKey))
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithAllAudiences(magiclink),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(issuer),
	)
	token, err := parser.ParseWithClaims(tokenString, &EmailRequest{}, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*EmailRequest)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, ErrInvalidToken)
	}
	return claims, nil

}

func GenerateToken(p Patron, secret []byte) (string, error) {
	now := time.Now()
	claims := CustomClaims{
		Patron: p,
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

func ValidateTokenString(tokenString string, secret []byte) (*CustomClaims, error) {

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithAllAudiences(audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(issuer),
	)
	token, err := parser.ParseWithClaims(tokenString, &CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// IssueToken validates a magic link token (magicLinkToken), fetches the patron from the database, and then returns a session token
func IssueToken(magicLinkToken string, db dbclient.DbClient) (string, *Patron, error) {

	err := godotenv.Load()

	if err != nil {
		console.Error("Unable to load .env")
		return "", nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}

	secret := []byte(os.Getenv(secretEnvKey))
	claims, err := VerifyMagicLinkToken(magicLinkToken)

	if err != nil {
		return "", nil, err
	}

	ctx := context.Background()
	patron, err := db.FetchPatronByEmail(ctx, claims.Email)

	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, dbclient.ErrPatronDoesNotExist
	}

	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrUnableToGenerateToken, err)
	}
	authPatron := Patron{
		UserID:        int(patron.ID),
		Email:         patron.Email,
		FirstName:     patron.FirstName,
		LastName:      patron.LastName,
		CanCheckout:   patron.CanCheckout == 1,
		CanPlaceHolds: patron.CanPlaceHolds == 1,
	}
	token, err := GenerateToken(authPatron, secret)

	if err != nil {
		return "", nil, fmt.Errorf("%w: %w", ErrUnableToGenerateToken, err)
	}

	return token, &authPatron, nil
}

func IssueMagicLinkToken(email string, db dbclient.DbClient) (string, error) {
	err := godotenv.Load()

	if err != nil {
		console.Error("Unable to load .env")
		return "", fmt.Errorf("%w: %w", ErrUnableToGenerateToken, err)
	}

	secret := []byte(os.Getenv(secretEnvKey))
	token, err := GenerateMagicLinkToken(email, secret)
	if err != nil {
		return "", err
	}
	return token, nil

}

// TODO: add UpdateCookie function to update sessions when a patron's auth level changes.

func ValidateToken(token string, db dbclient.DbClient) (*CustomClaims, error) {
	err := godotenv.Load()

	if err != nil {
		console.Error("Unable to load .env")
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}

	secret := []byte(os.Getenv(secretEnvKey))
	claims, err := ValidateTokenString(token, secret)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}
	ctx := context.Background()
	err, Checkout, PlaceHolds := db.CheckPatronAbilities(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, err)
	}
	if Checkout != claims.CanCheckout || PlaceHolds != claims.CanPlaceHolds {
		return nil, fmt.Errorf("%w: %w", ErrUnableToVerifyToken, ErrPatronLackingPermissions)
	}
	return claims, nil
}
