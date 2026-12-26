package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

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
func VerifyMagicLinkToken(tokenString string, secret []byte) (*EmailRequest, error) {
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
