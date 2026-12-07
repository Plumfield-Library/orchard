package db

import (
	"time"

	"github.com/uptrace/bun"
)

// RegisterModels must be called before using any many-to-many relations.
// Join tables have to be registered so bun can resolve them.
func RegisterModels(db *bun.DB) {
	db.RegisterModel(
		(*BookSeries)(nil),
		(*BranchCollection)(nil),
		(*BranchPatron)(nil),
		(*PatronCollection)(nil),
		(*TagBook)(nil),
	)
}

// ---------------------------------------------------------------------------
// Core entities
// ---------------------------------------------------------------------------

type Branch struct {
	bun.BaseModel `bun:"table:branches,alias:br" json:"-"`

	ID int64 `bun:"id,pk,autoincrement"`

	Collections []*Collection `bun:"m2m:branch_collections,join:Branch=Collection"`
	Patrons     []*Patron     `bun:"m2m:branch_patrons,join:Branch=Patron"`
}

type Collection struct {
	bun.BaseModel `bun:"table:collections,alias:col"`

	ID      int64  `bun:"id,pk,autoincrement"`
	Name    string `bun:"name,notnull,unique"`
	Lending bool   `bun:"lending,notnull"`

	Books    []*Book   `bun:"rel:has-many,join:id=collection"`
	Copies   []*Copy   `bun:"rel:has-many,join:id=collection"`
	Branches []*Branch `bun:"m2m:branch_collections,join:Collection=Branch"`
	Patrons  []*Patron `bun:"m2m:patron_collection,join:Collection=Patron"`
}

type Book struct {
	bun.BaseModel `bun:"table:books,alias:b" json:"-"`

	ID           int64     `bun:"id,pk,autoincrement" json:"id"`
	Title        string    `bun:"title,notnull" json:"title"`
	Authors      *string   `bun:"authors" json:"authors"`
	Description  *string   `bun:"description" json:"description"`
	BookReview   *string   `bun:"book_review" json:"book_review"`
	CreatedAt    time.Time `bun:"created_at,notnull,nullzero,default:current_timestamp" json:"created_at"`
	CollectionID int64     `bun:"collection,notnull" json:"collection"`

	Collection *Collection `bun:"rel:belongs-to,join:collection=id"`
	Copies     []*Copy     `bun:"rel:has-many,join:id=book"`
	Holds      []*Hold     `bun:"rel:has-many,join:id=book_id"`
	Series     []*Series   `bun:"m2m:book_series,join:Book=Series"`
	Tags       []*Tag      `bun:"m2m:tags_books,join:Book=Tag"`
}

type Copy struct {
	bun.BaseModel `bun:"table:copies,alias:cp"`

	ID              int64     `bun:"id,pk,autoincrement"`
	Barcode         *string   `bun:"barcode,unique"`
	Format          string    `bun:"format,notnull,default:'hardcover'"`
	BookID          int64     `bun:"book,notnull"`
	CallNumber      *string   `bun:"call_number"`
	LastInventoried time.Time `bun:"last_inventoried,notnull,nullzero,default:current_timestamp"`
	Status          string    `bun:"status,notnull,default:'present'"`
	CollectionID    int64     `bun:"collection,notnull"`

	Book       *Book       `bun:"rel:belongs-to,join:book=id"`
	Collection *Collection `bun:"rel:belongs-to,join:collection=id"`
	Checkouts  []*Checkout `bun:"rel:has-many,join:id=copy_id"`
}

type Series struct {
	bun.BaseModel `bun:"table:series,alias:s"`

	ID    int64  `bun:"id,pk,autoincrement"`
	Title string `bun:"title,notnull,unique"`

	Books []*Book `bun:"m2m:book_series,join:Series=Book"`
}

type Tag struct {
	bun.BaseModel `bun:"table:tags,alias:t"`

	ID   int64  `bun:"id,pk,autoincrement"`
	Name string `bun:"name,notnull,unique"`

	Books []*Book `bun:"m2m:tags_books,join:Tag=Book"`
}

type Patron struct {
	bun.BaseModel `bun:"table:patrons,alias:p"`

	ID            int64  `bun:"id,pk,autoincrement"`
	FirstName     string `bun:"first_name,notnull"`
	LastName      string `bun:"last_name,notnull"`
	CanCheckout   bool   `bun:"can_checkout,notnull"`
	CanPlaceHolds bool   `bun:"can_place_holds,notnull"`
	Email         string `bun:"email,notnull,unique"`

	Checkouts     []*Checkout          `bun:"rel:has-many,join:id=patron_id"`
	Holds         []*Hold              `bun:"rel:has-many,join:id=patron_id"`
	Registrations []*ClassRegistration `bun:"rel:has-many,join:id=patron"`
	Branches      []*Branch            `bun:"m2m:branch_patrons,join:Patron=Branch"`
	Collections   []*Collection        `bun:"m2m:patron_collection,join:Patron=Collection"`
}

// ---------------------------------------------------------------------------
// Circulation
// ---------------------------------------------------------------------------

type Checkout struct {
	bun.BaseModel `bun:"table:checkouts,alias:co"`

	ID         int64      `bun:"id,pk,autoincrement"`
	PlacedAt   time.Time  `bun:"placed_at,notnull,nullzero,default:current_timestamp"`
	ExpiresAt  time.Time  `bun:"expires_at,notnull"`
	ReturnedAt *time.Time `bun:"returned_at"`
	CopyID     int64      `bun:"copy_id,notnull"`
	PatronID   int64      `bun:"patron_id,notnull"`

	Copy   *Copy   `bun:"rel:belongs-to,join:copy_id=id"`
	Patron *Patron `bun:"rel:belongs-to,join:patron_id=id"`
}

type Hold struct {
	bun.BaseModel `bun:"table:holds,alias:h"`

	ID        int64     `bun:"id,pk,autoincrement"`
	PlacedAt  time.Time `bun:"placed_at,notnull,nullzero,default:current_timestamp"`
	ExpiresAt time.Time `bun:"expires_at,notnull"`
	PatronID  int64     `bun:"patron_id,notnull"`
	BookID    int64     `bun:"book_id,notnull"`

	Patron *Patron `bun:"rel:belongs-to,join:patron_id=id"`
	Book   *Book   `bun:"rel:belongs-to,join:book_id=id"`
}

// ---------------------------------------------------------------------------
// Classes
// ---------------------------------------------------------------------------

type Class struct {
	bun.BaseModel `bun:"table:classes,alias:cl"`

	ID       int64  `bun:"id,pk,autoincrement"`
	Title    string `bun:"title,notnull"`
	Capacity int    `bun:"capacity,notnull"`
	Active   bool   `bun:"active,notnull"`

	Registrations []*ClassRegistration `bun:"rel:has-many,join:id=class"`
}

type ClassRegistration struct {
	bun.BaseModel `bun:"table:class_registration,alias:cr"`

	ID          int64  `bun:"id,pk,autoincrement"`
	StudentName string `bun:"student_name,notnull"`
	ClassID     int64  `bun:"class,notnull"`
	PatronID    int64  `bun:"patron,notnull"`

	Class  *Class  `bun:"rel:belongs-to,join:class=id"`
	Patron *Patron `bun:"rel:belongs-to,join:patron=id"`
}

// ---------------------------------------------------------------------------
// Join tables
// ---------------------------------------------------------------------------

type BookSeries struct {
	bun.BaseModel `bun:"table:book_series"`

	BookID       int64 `bun:"book,pk"`
	SeriesID     int64 `bun:"series,pk"`
	SeriesNumber *int  `bun:"series_number"`

	Book   *Book   `bun:"rel:belongs-to,join:book=id"`
	Series *Series `bun:"rel:belongs-to,join:series=id"`
}

type BranchCollection struct {
	bun.BaseModel `bun:"table:branch_collections"`

	BranchID     int64 `bun:"branch,pk"`
	CollectionID int64 `bun:"collection,pk"`

	Branch     *Branch     `bun:"rel:belongs-to,join:branch=id"`
	Collection *Collection `bun:"rel:belongs-to,join:collection=id"`
}

type BranchPatron struct {
	bun.BaseModel `bun:"table:branch_patrons"`

	BranchID int64 `bun:"branch,pk"`
	PatronID int64 `bun:"patron,pk"`

	Branch *Branch `bun:"rel:belongs-to,join:branch=id"`
	Patron *Patron `bun:"rel:belongs-to,join:patron=id"`
}

type PatronCollection struct {
	bun.BaseModel `bun:"table:patron_collection"`

	CollectionID int64 `bun:"collection,pk"`
	PatronID     int64 `bun:"patrons,pk"`

	Collection *Collection `bun:"rel:belongs-to,join:collection=id"`
	Patron     *Patron     `bun:"rel:belongs-to,join:patrons=id"`
}

type TagBook struct {
	bun.BaseModel `bun:"table:tags_books"`

	TagID  int64 `bun:"tag,pk"`
	BookID int64 `bun:"book,pk"`

	Tag  *Tag  `bun:"rel:belongs-to,join:tag=id"`
	Book *Book `bun:"rel:belongs-to,join:book=id"`
}
