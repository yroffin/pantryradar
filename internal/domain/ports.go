package domain

import (
	"context"
	"time"
)

// Receipts stores the receipts that count.
type Receipts interface {
	// Save writes the receipt and its lines, all or nothing. It returns false when
	// the receipt is already there.
	Save(ctx context.Context, reading Reading) (bool, error)
	// List returns the receipts, oldest first, without the invalidated ones.
	List(ctx context.Context) ([]Receipt, error)
}

// ReceiptArchive gives the receipts as captured, invalidated ones included. A receipt is
// never edited: it is replaced whole by a new reading.
type ReceiptArchive interface {
	// All returns every receipt, newest first.
	All(ctx context.Context) ([]ArchivedReceipt, error)
	Get(ctx context.Context, number string) (ArchivedReceipt, error)
	PDF(ctx context.Context, number string) ([]byte, error)
	// Invalidate also forgets the failure of a previous reading.
	Invalidate(ctx context.Context, number string) error
	// Replace puts a new reading in place of the receipt of this number, all or nothing,
	// and makes it valid. It returns ErrNumberTaken when the new number is another's.
	Replace(ctx context.Context, number string, reading Reading) error
	// Refuse notes why a new reading failed. The receipt stays as it was.
	Refuse(ctx context.Context, number, reason string, readerVersion int, at time.Time) error
}

// Imports remembers the mails already read.
type Imports interface {
	List(ctx context.Context) ([]MailImport, error)
	// Find returns the trace of a mail.
	Find(ctx context.Context, messageID string) (MailImport, error)
	Record(ctx context.Context, trace MailImport, sources Sources) error
	Source(ctx context.Context, id string, kind SourceKind) ([]byte, error)
}

// Items stores the families of products.
type Items interface {
	List(ctx context.Context) ([]Item, error)
	// Save creates the item when its ID is empty, and returns it with its ID.
	Save(ctx context.Context, item Item) (Item, error)
}

// Products stores what is bought.
type Products interface {
	// List returns the products, by name.
	List(ctx context.Context) ([]Product, error)
	// Save creates the product when its ID is empty, and returns it with its ID.
	Save(ctx context.Context, product Product) (Product, error)
	// Move changes the family of a product, all or nothing, and returns that family with its ID.
	Move(ctx context.Context, move ProductMove) (Item, error)
}

// Aisles stores the map of the shop.
type Aisles interface {
	// List returns the aisles, by column then rank.
	List(ctx context.Context) ([]Aisle, error)
	Change(ctx context.Context, change AisleChange) error
}

// Arrangement is all that people made of the receipts: the links of the labels, the products, the
// families with what was said of them, the shopping list and the map.
type Arrangement interface {
	// Clear deletes it, all or nothing. Receipts, mails and collections stay.
	Clear(ctx context.Context) error
}

// Labels links receipt labels to products.
type Labels interface {
	// List returns the product ID of each sorted label, "" for an ignored label.
	List(ctx context.Context) (map[string]string, error)
	Assign(ctx context.Context, label, productID string) error
	// AssignAll links labels not sorted yet, and creates the products and families they need,
	// all or nothing.
	AssignAll(ctx context.Context, placements []Placement) error
	// Forget undoes links, all or nothing.
	Forget(ctx context.Context, removal Removal) error
}

// Placement is where a label goes. A product without ID is created, or shared when an earlier
// placement created it. So is the family named by Family when the product has no ItemID.
type Placement struct {
	Label   string
	Product Product
	Family  string
}

// Removal is what goes when labels are sorted again: their links, and the products and
// families that nothing uses any more.
type Removal struct {
	Labels     []string
	ProductIDs []string
	ItemIDs    []string
}

// Signals stores what people say about the stock.
type Signals interface {
	List(ctx context.Context) ([]Signal, error)
	Add(ctx context.Context, signal Signal) error
}

// ShoppingList stores the entries of the current list, one per item at most.
type ShoppingList interface {
	List(ctx context.Context) ([]ListEntry, error)
	// Put creates or replaces the entry of the item.
	Put(ctx context.Context, entry ListEntry) error
	Remove(ctx context.Context, itemID string) error
}

// Mail is a raw message (RFC 5322).
type Mail struct {
	MessageID string
	Raw       []byte
	// Sent tells that the mailbox holds it among the mails its owner sent.
	Sent bool
	// File tells that the operator gave it as a file.
	File bool
	// WithoutDMARC asks to accept it on the signature of its shop alone (ADR 0025).
	WithoutDMARC bool
}

// MailRef points to a mail of a mailbox.
type MailRef struct {
	MessageID string
	// Folder holds the mail, UID is its number there.
	Folder string
	UID    uint32
	// Sent tells that the folder is that of the mails sent by the owner.
	Sent bool
}

// Mailbox gives access to the receipt mails.
type Mailbox interface {
	// Open signs in. The session must be closed, and ends with ctx.
	Open(ctx context.Context) (MailSession, error)
}

// MailSession is an open mailbox.
type MailSession interface {
	// Search lists the receipt mails.
	Search(ctx context.Context) ([]MailRef, error)
	// Read returns false when the mail was deleted meanwhile.
	Read(ctx context.Context, ref MailRef) (Mail, bool, error)
	Close() error
}

// Scans keeps the history of the collections.
type Scans interface {
	// Save creates the collection when its ID is empty, and returns it with its ID.
	Save(ctx context.Context, run ScanRun) (ScanRun, error)
	Get(ctx context.Context, id string) (ScanRun, error)
	// List returns the last collections, newest first.
	List(ctx context.Context, limit int) ([]ScanRun, error)
	// Prune deletes all but the last ones.
	Prune(ctx context.Context, keep int) error
}

// ReceiptReader extracts the receipt of a mail.
type ReceiptReader interface {
	// Version grows each time the reader learns something: failed mails are then
	// read again.
	Version() int
	// Reconsiders tells whether a mail this version refused, for this reason, has to be read again:
	// a setting now accepts it, or whoever starts the collection does (Mail.WithoutDMARC).
	Reconsiders(reason string, withoutDMARC bool) bool
	// Read returns the sources it reached, even when it fails. The receipt then tells only
	// its channel, and its retailer and banner when the format was recognised.
	Read(ctx context.Context, mail Mail) (Receipt, Sources, error)
	// ReadPDF reads a stored receipt again. It does not know the channel.
	ReadPDF(ctx context.Context, pdf []byte) (Receipt, Sources, error)
}

// Clock gives the time and the location of the household.
type Clock interface {
	Now() time.Time
	Location() *time.Location
}
