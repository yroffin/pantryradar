// Package domain holds the entities and rules of the app. Standard library only,
// no I/O (ADR 0002).
package domain

import "time"

// Receipt is one till receipt: what was really paid for.
type Receipt struct {
	// Number identifies the receipt for good: store, date, till and ticket number.
	Number      string
	PurchasedAt time.Time
	Store       string
	TotalCents  int
	Lines       []Line
}

// Line is one line of a receipt, as printed.
type Line struct {
	Department  string
	Label       string
	AmountCents int
	Quantity    int
	// WeightGrams is 0 for products sold by the piece.
	WeightGrams int
}

// UnitPriceCents is the price of one piece, or of one kilogram for weighed products.
func (l Line) UnitPriceCents() int {
	if l.WeightGrams > 0 {
		return (l.AmountCents*1000 + l.WeightGrams/2) / l.WeightGrams
	}
	if l.Quantity < 1 {
		return l.AmountCents
	}
	return (l.AmountCents + l.Quantity/2) / l.Quantity
}

// ImportStatus tells how the import of a mail ended.
type ImportStatus string

// The statuses of an import.
const (
	ImportDone   ImportStatus = "done"
	ImportFailed ImportStatus = "failed"
)

// MailImport is the trace of one mail read by the scanner.
type MailImport struct {
	MessageID     string
	Status        ImportStatus
	Error         string
	ReceiptNumber string
	ReaderVersion int
	At            time.Time
}

// Settled tells whether the mail needs no other reading by this version of the
// reader: a failed mail is read again once the reader has changed.
func (m MailImport) Settled(readerVersion int) bool {
	return m.Status == ImportDone || m.ReaderVersion >= readerVersion
}
