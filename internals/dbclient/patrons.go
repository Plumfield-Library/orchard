package dbclient

import (
	"context"
	"errors"
	"fmt"
	"library-catalog/internals/db"
	"strings"
)

// Error returned when CreatePatron is unable to create a patron
var ErrUnableToCreatePatron = errors.New("unable to create patron")

// CreatePatron creates a new patron in the database.
//
// When sqlite errors out, CreatePatron will print the error and then return ErrUnableToCreatePatron
func (d *DbClient) CreatePatron(ctx context.Context, patron db.CreatePatronParams) error {
	patron.Email = strings.ToLower(strings.TrimSpace(patron.Email))
	_, err := d.conn.CreatePatron(ctx, patron)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCreatePatron, err)
	}
	return nil
}
