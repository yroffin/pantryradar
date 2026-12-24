package application

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// Search finds purchases by the words of their labels, and tells in which jar they went.
type Search struct {
	receipts domain.ReceiptArchive
	labels   domain.Labels
	products domain.Products
	items    domain.Items
}

// NewSearch builds the use case.
func NewSearch(receipts domain.ReceiptArchive, labels domain.Labels, products domain.Products, items domain.Items) *Search {
	return &Search{receipts: receipts, labels: labels, products: products, items: items}
}

// Place tells where the purchases of a label go.
type Place string

// The places, in the order they are listed.
const (
	PlaceJar      Place = "jar"
	PlaceUnsorted Place = "unsorted"
	PlaceIgnored  Place = "ignored"
)

var placeOrder = []Place{PlaceJar, PlaceUnsorted, PlaceIgnored}

// FoundPurchase is a line of a receipt.
type FoundPurchase struct {
	domain.Line
	ReceiptNumber string
	Retailer      domain.Retailer
	Banner        domain.Banner
	At            time.Time
	// Invalidated purchases are shown, but not added up.
	Invalidated bool
}

// FoundLabel is a label with its purchases, newest first.
type FoundLabel struct {
	Label string
	// Product is empty when the label is not sorted.
	Product     string
	Count       int
	AmountCents int
	Purchases   []FoundPurchase
}

// FoundPlace is a jar, the labels to sort or those ignored, with what was found there.
type FoundPlace struct {
	Place Place
	// Item is the family of the jar, empty for the other places.
	Item        domain.Item
	Count       int
	AmountCents int
	Labels      []FoundLabel
}

// Find looks for the words in the labels, as printed and spelled out, and in the names of
// their products. The jars come first, the most bought first.
func (u *Search) Find(ctx context.Context, typed string) ([]FoundPlace, error) {
	terms, err := domain.NewSearchTerms(typed)
	if err != nil {
		return nil, err
	}
	receipts, err := u.receipts.All(ctx)
	if err != nil {
		return nil, err
	}
	links, err := u.labels.List(ctx)
	if err != nil {
		return nil, err
	}
	products, err := u.products.List(ctx)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	productByID := make(map[string]domain.Product, len(products))
	for _, p := range products {
		productByID[p.ID] = p
	}
	itemByID := make(map[string]domain.Item, len(items))
	for _, i := range items {
		itemByID[i.ID] = i
	}

	// A label not kept has a nil entry: its words are read once.
	found := map[string]*FoundLabel{}
	for _, r := range receipts {
		for _, l := range r.Lines {
			label, seen := found[l.Label]
			if !seen {
				product := productByID[links[l.Label]].Name
				if terms.Match(l.Label, domain.ReadLabel(l.Label, l.Department).String(), product) {
					label = &FoundLabel{Label: l.Label, Product: product}
				}
				found[l.Label] = label
			}
			if label == nil {
				continue
			}
			label.Purchases = append(label.Purchases,
				FoundPurchase{Line: l, ReceiptNumber: r.Number, Retailer: r.Retailer, Banner: r.Banner, At: r.PurchasedAt, Invalidated: r.Invalidated})
			if !r.Invalidated {
				label.Count++
				label.AmountCents += l.AmountCents
			}
		}
	}

	type key struct {
		place  Place
		itemID string
	}
	places := map[key]*FoundPlace{}
	for _, label := range found {
		if label == nil {
			continue
		}
		at := key{place: PlaceUnsorted}
		productID, linked := links[label.Label]
		if product, sorted := productByID[productID]; sorted {
			at = key{PlaceJar, product.ItemID}
		} else if linked && productID == "" {
			at = key{place: PlaceIgnored}
		}
		place, ok := places[at]
		if !ok {
			place = &FoundPlace{Place: at.place, Item: itemByID[at.itemID]}
			places[at] = place
		}
		place.Count += label.Count
		place.AmountCents += label.AmountCents
		place.Labels = append(place.Labels, *label)
	}

	out := make([]FoundPlace, 0, len(places))
	for _, place := range places {
		slices.SortFunc(place.Labels, func(a, b FoundLabel) int {
			return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
		})
		out = append(out, *place)
	}
	slices.SortFunc(out, func(a, b FoundPlace) int {
		return cmp.Or(cmp.Compare(slices.Index(placeOrder, a.Place), slices.Index(placeOrder, b.Place)),
			cmp.Compare(b.Count, a.Count), cmp.Compare(a.Item.Name, b.Item.Name))
	})
	return out, nil
}
