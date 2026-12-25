// Package domain holds the entities and rules of the app. Standard library only,
// no I/O (ADR 0002).
package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Retailer is the shop chain that printed a receipt, "" when it is not known.
type Retailer string

// The retailers whose receipts are read.
const (
	RetailerU         Retailer = "u"
	RetailerCarrefour Retailer = "carrefour"
	RetailerFourgon   Retailer = "fourgon"
)

// Banner is the kind of shop of a retailer, "" when there is none. It is shown, no rule uses it.
type Banner string

// The banners of Carrefour.
const (
	BannerContact Banner = "contact"
	BannerMarket  Banner = "market"
	BannerExpress Banner = "express"
)

// cutWidth is the length from which the label of a retailer may be cut. Carrefour cuts at 18 or
// 20 characters, depending on the shop.
var cutWidth = map[Retailer]int{RetailerCarrefour: 18}

// MayCut tells whether the end of this label may be missing.
func (r Retailer) MayCut(label string) bool {
	width := cutWidth[r]
	return width > 0 && utf8.RuneCountInString(label) >= width
}

// lastBrackets is what ends a label of Le Fourgon: "Penne [350g] [Le Fourgon]".
var lastBrackets = regexp.MustCompile(`^(.*\S)\s*\[([^\[\]]*)\]$`)

// WithoutBrand gives a label without the brand that Le Fourgon prints last. The labels of the other shops
// do not change, nor does a label that ends with its size.
func WithoutBrand(label string, retailers []Retailer) string {
	if !slices.Contains(retailers, RetailerFourgon) {
		return label
	}
	m := lastBrackets.FindStringSubmatch(strings.TrimSpace(label))
	if m == nil || ContentOf(m[2]) != (Content{}) {
		return label
	}
	return m[1]
}

// Channel is the way a receipt came, "" when it is not known.
type Channel string

// The channels.
const (
	// ChannelShopMail is a mail of the shop itself.
	ChannelShopMail Channel = "shop_mail"
	// ChannelForwarded is a mail of the household.
	ChannelForwarded Channel = "forwarded"
	// ChannelUpload is a file given in the app.
	ChannelUpload Channel = "upload"
)

// Receipt is one till receipt: what was really paid for.
type Receipt struct {
	// Number identifies the receipt for good: store, date, till and ticket number.
	Number      string
	PurchasedAt time.Time
	Store       string
	Retailer    Retailer
	Banner      Banner
	Channel     Channel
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

// DepartmentAmount is what a receipt says was spent in a department.
type DepartmentAmount struct {
	Department  string
	AmountCents int
}

// Departments adds up the lines of each department, in printed order.
func (r Receipt) Departments() []DepartmentAmount {
	out, index := []DepartmentAmount{}, map[string]int{}
	for _, l := range r.Lines {
		i, seen := index[l.Department]
		if !seen {
			i = len(out)
			index[l.Department] = i
			out = append(out, DepartmentAmount{Department: l.Department})
		}
		out[i].AmountCents += l.AmountCents
	}
	return out
}

// Pieces is the number of articles.
func (r Receipt) Pieces() int {
	n := 0
	for _, l := range r.Lines {
		n += l.Quantity
	}
	return n
}

// Sources is what a receipt was read from, kept to check the reader. A failed reading
// holds what was obtained before the failure.
type Sources struct {
	// Mail is the message without its other attachments.
	Mail []byte
	PDF  []byte
	// Text is what the parser received.
	Text string
	// Subject and SentAt are those written in the mail. SentAt is zero when there is none.
	Subject string
	SentAt  time.Time
}

// SourceKind names one of the sources.
type SourceKind string

// The kinds of sources.
const (
	SourceMail SourceKind = "mail"
	SourcePDF  SourceKind = "pdf"
	SourceText SourceKind = "text"
)

// Reading is a receipt with what it was read from, by which reader and when.
type Reading struct {
	Receipt       Receipt
	Sources       Sources
	ReaderVersion int
	At            time.Time
}

// ArchivedReceipt is a receipt as captured.
type ArchivedReceipt struct {
	Receipt
	// Invalidated receipts count nowhere until they are read again.
	Invalidated bool
	// Problem is the reason why the last new reading failed. The receipt is then as it was before.
	Problem string
	Text    string
	HasPDF  bool
	// ReaderVersion and ReadAt describe the last reading. Zero when it is not known.
	ReaderVersion int
	ReadAt        time.Time
}

// ToRead tells whether the receipt waits for a new reading: once after it was
// invalidated, then only by a newer reader.
func (r ArchivedReceipt) ToRead(readerVersion int) bool {
	return r.Invalidated && (r.Problem == "" || r.ReaderVersion < readerVersion)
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
	ID            string
	MessageID     string
	Status        ImportStatus
	Error         string
	ReceiptNumber string
	// Retailer is "" when the format of the receipt was not recognised.
	Retailer Retailer
	// Banner is "" when there is none, or when the reading failed before it.
	Banner        Banner
	Channel       Channel
	ReaderVersion int
	At            time.Time
	// Subject and SentAt come from the sources. Filled by the storage, empty on the oldest mails.
	Subject string
	SentAt  time.Time
	// Kept lists the sources stored. Filled by the storage.
	Kept []SourceKind
}

// Settled tells whether the mail needs no other reading by this version of the
// reader: a failed mail is read again once the reader has changed.
func (m MailImport) Settled(readerVersion int) bool {
	return m.Status == ImportDone || m.ReaderVersion >= readerVersion
}
