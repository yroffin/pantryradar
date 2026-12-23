package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Kind says how an item comes back in the shopping.
type Kind string

// The kinds of items.
const (
	// KindCyclic items are proposed when their rhythm says they run out.
	KindCyclic Kind = "cyclic"
	// KindAlways items are proposed before every order.
	KindAlways Kind = "always"
	// KindOccasional items are never proposed.
	KindOccasional Kind = "occasional"
)

// Valid tells whether the kind is known.
func (k Kind) Valid() bool {
	return k == KindCyclic || k == KindAlways || k == KindOccasional
}

// Item is a generic product of the household: "Beurre", whatever its brand.
type Item struct {
	ID   string
	Name string
	Kind Kind
	// ManualDays is how long one unit lasts, given by a person while there are too
	// few purchases to compute it. 0 when not given.
	ManualDays int
}

// MaxNameLength is the longest name of an item, in characters.
const MaxNameLength = 60

// CleanName trims a name and collapses its spaces. It refuses an empty or too long name.
func CleanName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return "", Invalid("name is empty")
	}
	if utf8.RuneCountInString(name) > MaxNameLength {
		return "", Invalid("name is longer than 60 characters")
	}
	return name, nil
}

// LabelUse is a receipt label with what is known of it from the receipts.
type LabelUse struct {
	Label      string
	Department string
	Count      int
	Last       time.Time
}

// ListEntry is an item to buy.
type ListEntry struct {
	ItemID  string
	AddedAt time.Time
	// Done is set while ordering, once the item is in the cart of the shop.
	Done bool
}

// BoughtBy tells whether a purchase made at t fulfils the entry. An older purchase
// does not: importing the history must not empty the list.
func (e ListEntry) BoughtBy(t time.Time) bool { return t.After(e.AddedAt) }

// SignalKind is what a person said about the stock of an item.
type SignalKind string

// The kinds of signals.
const (
	SignalStillHave       SignalKind = "still_have"
	SignalRanOut          SignalKind = "ran_out"
	SignalBoughtElsewhere SignalKind = "bought_elsewhere"
)

// Valid tells whether the kind of signal is known.
func (k SignalKind) Valid() bool {
	return k == SignalStillHave || k == SignalRanOut || k == SignalBoughtElsewhere
}

// Signal is what a person said about the stock of an item, and when.
type Signal struct {
	ItemID string
	Kind   SignalKind
	At     time.Time
}
