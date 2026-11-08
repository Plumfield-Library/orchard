package dbclient

import (
	"context"
	"errors"
	"fmt"
	"library-catalog/internals/db"
	"time"

	_ "modernc.org/sqlite"
)

type CheckoutParams struct {
	Copy   int64
	Patron int64
	Due    string
}

var ErrUnableToCheckOut = errors.New("unable to check out copy")
var ErrUnableToReturnCheckout = errors.New("unable to return checkout")
var ErrUnableToExtendCheckout = errors.New("unable to extend checkout(s)")
var ErrUnableToFetchCheckouts = errors.New("unable to fetch checkouts")

func (d *DbClient) CreateCheckout(ctx context.Context, checkout CheckoutParams) error {
	if checkout.Due == "" {
		checkout.Due = time.Now().UTC().AddDate(0, 0, 45).Format("2006-01-02 15:04:05")
	}

	var req = db.CreateCheckoutParams{PatronID: checkout.Patron, ID: checkout.Copy, ExpiresAt: checkout.Due}

	// Throw away the response since we don't need it
	_, err := d.conn.CreateCheckout(ctx, req)
	if err != nil {

		return fmt.Errorf("%w: %w", ErrUnableToCheckOut, err)
	}
	return nil

}

func (d *DbClient) ReturnCheckout(ctx context.Context, tx int64) error {

	// Throw away response. If the checkout does not exist or is already checked in, this will fail silently because it is non-destructive. If the checkout fails to return for another reason, this will fail loudly.
	_, err := d.conn.ReturnCheckout(ctx, tx)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToReturnCheckout, err)
	}
	return nil
}

func (d *DbClient) ExtendCheckouts(ctx context.Context, copies []int64, due int) error {
	dueDate := time.Now().UTC().AddDate(0, 0, due).Format("2006-01-02 15:04:05")
	_, err := d.conn.ExtendDueDates(ctx, db.ExtendDueDatesParams{ExpiresAt: dueDate, CopyIds: copies})
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToExtendCheckout, err)
	}
	return nil
}

func (d *DbClient) CountCheckoutsForBook(ctx context.Context, book int64) (int64, error) {
	checkouts, err := d.conn.FetchActiveCheckoutsForBook(ctx, book)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrUnableToFetchCheckouts, err)
	}
	return checkouts, err
}
