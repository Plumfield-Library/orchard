package db

import (
	"context"
	"fmt"
	"time"

	"github.com/Plumfield-Library/orchard/internals/types"
	"github.com/uptrace/bun"
)

// entityModels are listed parents-first so FK targets exist before the tables
// that reference them (Book -> Collection, Copy -> Book, Checkout -> Copy, ...).
var entityModels = []interface{}{
	(*Branch)(nil),
	(*Collection)(nil),
	(*Series)(nil),
	(*Tag)(nil),
	(*Patron)(nil),
	(*Book)(nil),
	(*Copy)(nil),
	(*Checkout)(nil),
	(*Hold)(nil),
	(*Class)(nil),
	(*ClassRegistration)(nil),
	(*User)(nil),
}

// joinModels are the m2m join tables. They must be registered with bun before
// any m2m relation is used, and created after the entities they reference.
var joinModels = []interface{}{
	(*BookSeries)(nil),
	(*BranchCollection)(nil),
	(*BranchPatron)(nil),
	(*PatronCollection)(nil),
	(*TagBook)(nil),
}

// RegisterModels must be called before using any many-to-many relations.
// Join tables have to be registered so bun can resolve them.
func RegisterModels(db *bun.DB) {
	db.RegisterModel(joinModels...)
}

// CreateTables creates any tables that don't already exist. It never alters
// existing tables, so schema changes to existing tables need a migration.
func CreateTables(ctx context.Context, db *bun.DB) error {
	for _, group := range [][]interface{}{entityModels, joinModels} {
		for _, m := range group {
			if _, err := db.NewCreateTable().
				Model(m).
				IfNotExists().
				WithForeignKeys().
				Exec(ctx); err != nil {
				return fmt.Errorf("create table for %T: %w", m, err)
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Core entities
// ---------------------------------------------------------------------------

type Branch struct {
	bun.BaseModel `bun:"table:branches,alias:br" json:"-"`

	ID int64 `bun:"id,pk,autoincrement" json:"id"`

	Collections []*Collection `bun:"m2m:branch_collections,join:Branch=Collection" json:"bun_collections,omitempty" tstype:"-"`
	Patrons     []*Patron     `bun:"m2m:branch_patrons,join:Branch=Patron" json:"bun_patrons,omitempty" tstype:"-"`
}

type Collection struct {
	bun.BaseModel `bun:"table:collections,alias:col" json:"-"`

	ID      int64  `bun:"id,pk,autoincrement" json:"id"`
	Name    string `bun:"name,notnull,unique" json:"name"`
	Lending bool   `bun:"lending,notnull" json:"lending"`

	Books    []*Book   `bun:"rel:has-many,join:id=collection" json:"bun_books,omitempty" tstype:"-"`
	Copies   []*Copy   `bun:"rel:has-many,join:id=collection" json:"bun_copies,omitempty" tstype:"-"`
	Branches []*Branch `bun:"m2m:branch_collections,join:Collection=Branch" json:"bun_branches,omitempty" tstype:"-"`
	Patrons  []*Patron `bun:"m2m:patron_collection,join:Collection=Patron" json:"bun_patrons,omitempty" tstype:"-"`
}

type Book struct {
	bun.BaseModel `bun:"table:books,alias:b" json:"-"`

	ID           int64       `bun:"id,pk,autoincrement" json:"id"`
	Title        string      `bun:"title,notnull" json:"title"`
	Authors      *string     `bun:"authors" json:"authors"`
	Description  *string     `bun:"description" json:"description"`
	BookReview   *string     `bun:"book_review" json:"book_review"`
	CreatedAt    time.Time   `bun:"created_at,notnull,nullzero,default:current_timestamp" json:"created_at"`
	CollectionID int64       `bun:"collection,notnull" json:"collection"`
	Value        float64     `bun:"value,nullzero,default:8.00" json:"value"`
	CallNumber   string      `bun:"call_number" json:"call_number"`
	Collection   *Collection `bun:"rel:belongs-to,join:collection=id" json:"bun_collection,omitempty" tstype:"-"`
	Copies       []*Copy     `bun:"rel:has-many,join:id=book" json:"bun_copies,omitempty" tstype:"-"`
	Holds        []*Hold     `bun:"rel:has-many,join:id=book_id" json:"bun_holds,omitempty" tstype:"-"`
	Series       []*Series   `bun:"m2m:book_series,join:Book=Series" json:"bun_series,omitempty" tstype:"-"`
	Tags         []*Tag      `bun:"m2m:tags_books,join:Book=Tag" json:"bun_tags,omitempty"`
}

type Copy struct {
	bun.BaseModel `bun:"table:copies,alias:cp" json:"-"`

	ID              int64     `bun:"id,pk,autoincrement" json:"id"`
	Barcode         *string   `bun:"barcode,unique" json:"barcode"`
	Format          string    `bun:"format,notnull,default:'hardcover'" json:"format"`
	BookID          int64     `bun:"book,notnull" json:"book"`
	LastInventoried time.Time `bun:"last_inventoried,notnull,nullzero,default:current_timestamp" json:"last_inventoried"`
	Status          string    `bun:"status,notnull,default:'present'" json:"status"`
	CollectionID    int64     `bun:"collection,notnull" json:"collection"`

	Book       *Book       `bun:"rel:belongs-to,join:book=id" json:"bun_book,omitempty" tstype:"-"`
	Collection *Collection `bun:"rel:belongs-to,join:collection=id" json:"bun_collection,omitempty" tstype:"-"`
	Checkouts  []*Checkout `bun:"rel:has-many,join:id=copy_id" json:"bun_checkouts,omitempty" tstype:"-"`
}

type Series struct {
	bun.BaseModel `bun:"table:series,alias:s" json:"-"`

	ID    int64  `bun:"id,pk,autoincrement" json:"id"`
	Title string `bun:"title,notnull,unique" json:"title"`

	Books []*Book `bun:"m2m:book_series,join:Series=Book" json:"bun_books,omitempty" tstype:"-"`
}

type Tag struct {
	bun.BaseModel `bun:"table:tags,alias:t" json:"-"`

	ID   int64  `bun:"id,pk,autoincrement" json:"id"`
	Name string `bun:"name,notnull,unique" json:"name"`

	Books []*Book `bun:"m2m:tags_books,join:Tag=Book" json:"bun_books,omitempty" tstype:"-"`
}

type Patron struct {
	bun.BaseModel `bun:"table:patrons,alias:p" json:"-"`

	ID            int64  `bun:"id,pk,autoincrement" json:"id"`
	FirstName     string `bun:"first_name,notnull" json:"first_name"`
	LastName      string `bun:"last_name,notnull" json:"last_name"`
	CanCheckout   bool   `bun:"can_checkout,notnull" json:"can_checkout"`
	CanPlaceHolds bool   `bun:"can_place_holds,notnull" json:"can_place_holds"`
	Email         string `bun:"email,notnull,unique" json:"email"`

	Checkouts     []*Checkout          `bun:"rel:has-many,join:id=patron_id" json:"bun_checkouts,omitempty" tstype:"-"`
	Holds         []*Hold              `bun:"rel:has-many,join:id=patron_id" json:"bun_holds,omitempty" tstype:"-"`
	Registrations []*ClassRegistration `bun:"rel:has-many,join:id=patron" json:"bun_registrations,omitempty" tstype:"-"`
	Branches      []*Branch            `bun:"m2m:branch_patrons,join:Patron=Branch" json:"bun_branches,omitempty" tstype:"-"`
	Collections   []*Collection        `bun:"m2m:patron_collection,join:Patron=Collection" json:"bun_collections,omitempty" tstype:"-"`
}

type User struct {
	bun.BaseModel `bun:"table:users,alias:u" json:"-"`
	ID            int64                  `bun:"id,pk,autoincrement" json:"id"`
	FirstName     string                 `bun:"first_name,notnull" json:"first_name"`
	LastName      string                 `bun:"last_name,notnull" json:"last_name"`
	Email         string                 `bun:"email,notnull,unique" json:"email"`
	Permissions   types.AdminPermissions `bun:"permissions,type:text" json:"permissions"`
}

// ---------------------------------------------------------------------------
// Circulation
// ---------------------------------------------------------------------------

type Checkout struct {
	bun.BaseModel `bun:"table:checkouts,alias:co" json:"-"`

	ID         int64      `bun:"id,pk,autoincrement" json:"id"`
	PlacedAt   time.Time  `bun:"placed_at,notnull,nullzero,default:current_timestamp" json:"placed_at"`
	ExpiresAt  time.Time  `bun:"expires_at,notnull" json:"expires_at"`
	ReturnedAt *time.Time `bun:"returned_at" json:"returned_at"`
	CopyID     int64      `bun:"copy_id,notnull" json:"copy_id"`
	PatronID   int64      `bun:"patron_id,notnull" json:"patron_id"`

	Copy   *Copy   `bun:"rel:belongs-to,join:copy_id=id" json:"bun_copy,omitempty" tstype:"-"`
	Patron *Patron `bun:"rel:belongs-to,join:patron_id=id" json:"bun_patron,omitempty" tstype:"-"`
}

type Hold struct {
	bun.BaseModel `bun:"table:holds,alias:h" json:"-"`

	ID        int64      `bun:"id,pk,autoincrement" json:"id"`
	PlacedAt  time.Time  `bun:"placed_at,notnull" json:"placed_at"`
	ExpiresAt time.Time  `bun:"expires_at,notnull" json:"expires_at"`
	PatronID  int64      `bun:"patron_id,notnull" json:"patron_id"`
	BookID    int64      `bun:"book_id,notnull" json:"book_id"`
	ClosedAt  *time.Time `bun:"closed_at" json:"closed_at,omitempty"`
	// rational for the hold being closed. can be 'expired', 'relased', or 'fufilled'
	CloseReason *string `bun:"close_reason" json:"close_reason,omitempty"`

	Patron *Patron `bun:"rel:belongs-to,join:patron_id=id" json:"bun_patron,omitempty" tstype:"-"`
	Book   *Book   `bun:"rel:belongs-to,join:book_id=id" json:"book,omitempty"`
}

// ---------------------------------------------------------------------------
// Classes
// ---------------------------------------------------------------------------

type Class struct {
	bun.BaseModel `bun:"table:classes,alias:cl" json:"-"`

	ID       int64  `bun:"id,pk,autoincrement" json:"id"`
	Title    string `bun:"title,notnull" json:"title"`
	Capacity int    `bun:"capacity,notnull" json:"capacity"`
	Active   bool   `bun:"active,notnull" json:"active"`

	Registrations []*ClassRegistration `bun:"rel:has-many,join:id=class" json:"bun_registrations,omitempty" tstype:"-"`
}

type ClassRegistration struct {
	bun.BaseModel `bun:"table:class_registration,alias:cr" json:"-"`

	ID          int64  `bun:"id,pk,autoincrement" json:"id"`
	StudentName string `bun:"student_name,notnull" json:"student_name"`
	ClassID     int64  `bun:"class,notnull" json:"class"`
	PatronID    int64  `bun:"patron,notnull" json:"patron"`

	Class  *Class  `bun:"rel:belongs-to,join:class=id" json:"bun_class,omitempty" tstype:"-"`
	Patron *Patron `bun:"rel:belongs-to,join:patron=id" json:"bun_patron,omitempty" tstype:"-"`
}

// ---------------------------------------------------------------------------
// Join tables
// ---------------------------------------------------------------------------

type BookSeries struct {
	bun.BaseModel `bun:"table:book_series" json:"-"`

	BookID       int64 `bun:"book,pk" json:"book"`
	SeriesID     int64 `bun:"series,pk" json:"series"`
	SeriesNumber *int  `bun:"series_number" json:"series_number"`

	Book   *Book   `bun:"rel:belongs-to,join:book=id" json:"bun_book,omitempty" tstype:"-"`
	Series *Series `bun:"rel:belongs-to,join:series=id" json:"bun_series,omitempty" tstype:"-"`
}

type BranchCollection struct {
	bun.BaseModel `bun:"table:branch_collections" json:"-"`

	BranchID     int64 `bun:"branch,pk" json:"branch"`
	CollectionID int64 `bun:"collection,pk" json:"collection"`

	Branch     *Branch     `bun:"rel:belongs-to,join:branch=id" json:"bun_branch,omitempty" tstype:"-"`
	Collection *Collection `bun:"rel:belongs-to,join:collection=id" json:"bun_collection,omitempty" tstype:"-"`
}

type BranchPatron struct {
	bun.BaseModel `bun:"table:branch_patrons" json:"-"`

	BranchID int64 `bun:"branch,pk" json:"branch"`
	PatronID int64 `bun:"patron,pk" json:"patron"`

	Branch *Branch `bun:"rel:belongs-to,join:branch=id" json:"bun_branch,omitempty" tstype:"-"`
	Patron *Patron `bun:"rel:belongs-to,join:patron=id" json:"bun_patron,omitempty" tstype:"-"`
}

type PatronCollection struct {
	bun.BaseModel `bun:"table:patron_collection" json:"-"`

	CollectionID int64 `bun:"collection,pk" json:"collection"`
	PatronID     int64 `bun:"patrons,pk" json:"patrons"`

	Collection *Collection `bun:"rel:belongs-to,join:collection=id" json:"bun_collection,omitempty" tstype:"-"`
	Patron     *Patron     `bun:"rel:belongs-to,join:patrons=id" json:"bun_patron,omitempty" tstype:"-"`
}

type TagBook struct {
	bun.BaseModel `bun:"table:tags_books" json:"-"`

	TagID  int64 `bun:"tag,pk" json:"tag"`
	BookID int64 `bun:"book,pk" json:"book"`

	Tag  *Tag  `bun:"rel:belongs-to,join:tag=id" json:"bun_tag,omitempty" tstype:"-"`
	Book *Book `bun:"rel:belongs-to,join:book=id" json:"bun_book,omitempty" tstype:"-"`
}
