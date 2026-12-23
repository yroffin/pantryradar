package domain

import (
	"context"
	"time"
)

// Receipts stores receipts. They are never changed once written.
type Receipts interface {
	// Save writes the receipt and its lines, all or nothing. It returns false when
	// the receipt is already there.
	Save(ctx context.Context, receipt Receipt, pdf []byte) (bool, error)
	// List returns every receipt, oldest first.
	List(ctx context.Context) ([]Receipt, error)
}

// Imports remembers the mails already read.
type Imports interface {
	List(ctx context.Context) ([]MailImport, error)
	Record(ctx context.Context, trace MailImport) error
}

// Items stores the generic products.
type Items interface {
	List(ctx context.Context) ([]Item, error)
	// Save creates the item when its ID is empty, and returns it with its ID.
	Save(ctx context.Context, item Item) (Item, error)
}

// Labels links receipt labels to items.
type Labels interface {
	// List returns the item ID of each sorted label, "" for an ignored label.
	List(ctx context.Context) (map[string]string, error)
	Assign(ctx context.Context, label, itemID string) error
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
}

// Mailbox gives access to the receipt mails.
type Mailbox interface {
	// Each calls handle for every receipt mail whose message ID is not skipped.
	Each(ctx context.Context, skip func(messageID string) bool, handle func(Mail) error) error
}

// ReceiptReader extracts the receipt of a mail.
type ReceiptReader interface {
	// Version grows each time the reader learns something: failed mails are then
	// read again.
	Version() int
	Read(ctx context.Context, mail Mail) (receipt Receipt, pdf []byte, err error)
}

// Clock gives the time and the location of the household.
type Clock interface {
	Now() time.Time
	Location() *time.Location
}
