package transactions

import (
	"context"
	"errors"
	"fmt"
	"library-catalog/internals/dbclient"
	"time"
)

type Transactions struct {
	client *dbclient.DbClient
}

type CheckoutRequest struct {
	Barcode string
	Patron  int64
	Due     string
	Copy    int64
}

var ErrUnableToInitClient = errors.New("unable to init new transaction client")
var ErrUnableToCheckoutCopy = errors.New("unable to checkout copy")
var ErrBookIsOnHold = errors.New("there are more holds than available copies ")

func New(dbURL string, authToken string) (*Transactions, error) {
	// TODO: adjust dbclient to accept auth token for turso dbs
	client, err := dbclient.New(dbURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnableToInitClient, err)
	}
	return &Transactions{client: client}, nil
}

func (t *Transactions) Close() error {
	return t.client.Close()
}

// CheckoutCopy checks out a book in the system for a given patron. It assumes that the patron's ability to checkout books has been checked previously. If the book is already on hold, and there are not enough copies to cover all holds and the checkout, CheckoutCopy will reject the request.
func (t *Transactions) CheckoutCopy(ctx context.Context, request CheckoutRequest) error {

	// 1. set due date
	if request.Due == "" {
		request.Due = time.Now().UTC().AddDate(0, 0, 45).Format("2006-01-02 15:04:05")
	}

	// 2. fetch copy data based on barcode
	copyRecord, err := t.client.FetchCopyByBarcode(ctx, request.Barcode)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCheckoutCopy, err)
	}

	// 3. check if book is on hold and if there are no available copies
	countThatExist, existErr := t.client.CountCopiesForBook(ctx, copyRecord.Book)
	holds, holdErr := t.client.FetchHoldsForBook(ctx, copyRecord.Book)
	totalCheckedOut, ChErr := t.client.CountCheckoutsForBook(ctx, copyRecord.Book)

	if existErr != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCheckoutCopy, existErr)
	}
	if holdErr != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCheckoutCopy, holdErr)
	}
	if ChErr != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCheckoutCopy, ChErr)
	}

	// Take all that are exist, and then subtract the number that are checked out. Compare that to the number of active holds
	if countThatExist-int(totalCheckedOut) <= len(holds) {
		return fmt.Errorf("%w: %w", ErrUnableToCheckoutCopy, ErrBookIsOnHold)
	}

	// 4. create the request struct
	checkoutReq := dbclient.CheckoutParams{
		Copy:   copyRecord.ID,
		Patron: request.Patron,
		Due:    request.Due,
	}

	// 5. apply changes to the database
	checkoutErr := t.client.CreateCheckout(ctx, checkoutReq)
	if checkoutErr != nil {
		return fmt.Errorf("%w: %w", ErrUnableToCheckoutCopy, checkoutErr)
	}
	return nil

}

func (t *Transactions) ReturnCheckout(ctx context.Context, tx int64) error {
	return t.client.ReturnCheckout(ctx, tx)

}

func (t *Transactions) ExtendCheckouts(ctx context.Context, copies []int64, due int) error {

	dueDate := time.Now().UTC().AddDate(0, 0, due).Format("2006-01-02 15:04:05")
	return t.client.ExtendCheckouts(ctx, copies, dueDate)

}
