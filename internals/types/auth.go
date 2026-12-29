package types

import "github.com/golang-jwt/jwt/v5"

type Account struct {
	Email     string             `json:"email"`
	ID        int64              `json:"user_id"`
	FirstName string             `json:"first_name"`
	LastName  string             `json:"last_name"`
	IsAdmin   bool               `json:"is_admin"`
	Admin     *AdminPermissions  `json:"admin_permissions,omitempty"`
	Patron    *PatronPermissions `json:"patron_permissions,omitempty"`
}
type PatronPermissions struct {
	Holds    bool `json:"place_holds"`
	Checkout bool `json:"checkout_books"`
}
type CustomClaims struct {
	User                 Account
	jwt.RegisteredClaims `tstype:"-"`
}
type AdminPermissions struct {
	WriteBooks       bool `json:"write_books"`
	WriteCollections bool `json:"write_collections"`
	WritePatrons     bool `json:"write_patrons"`
	WriteSeries      bool `json:"write_series"`
	WriteTags        bool `json:"write_tags"`
	WriteCheckouts   bool `json:"write_checkouts"`
}
