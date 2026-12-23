package application

import (
	"cmp"
	"context"
	"slices"

	"github.com/yroffin/placard/internal/domain"
)

// Shelf is an item of the pantry with its estimated stock.
type Shelf struct {
	domain.Forecast
	OnList bool
	Review bool
}

// Pantry estimates what is left at home.
type Pantry struct {
	receipts domain.Receipts
	items    domain.Items
	labels   domain.Labels
	signals  domain.Signals
	list     domain.ShoppingList
	clock    domain.Clock
}

// NewPantry builds the use case.
func NewPantry(receipts domain.Receipts, items domain.Items, labels domain.Labels, signals domain.Signals,
	list domain.ShoppingList, clock domain.Clock) *Pantry {
	return &Pantry{receipts: receipts, items: items, labels: labels, signals: signals, list: list, clock: clock}
}

var statusOrder = []domain.Status{domain.StatusLow, domain.StatusOK, domain.StatusUnknown, domain.StatusForgotten}

// Shelves returns every item, what runs out first at the top.
func (u *Pantry) Shelves(ctx context.Context) ([]Shelf, error) {
	h, err := loadHistory(ctx, u.receipts, u.labels)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	signals, err := u.signals.List(ctx)
	if err != nil {
		return nil, err
	}
	entries, err := u.list.List(ctx)
	if err != nil {
		return nil, err
	}
	loc := u.clock.Location()
	today := domain.DayOf(u.clock.Now(), loc)
	shelves := []Shelf{}
	for _, item := range items {
		f := domain.NewForecast(item, h.purchases(item.ID, loc), dated(signals, item.ID, u.clock), today)
		listed := slices.ContainsFunc(entries, func(e domain.ListEntry) bool { return e.ItemID == item.ID })
		shelves = append(shelves, Shelf{Forecast: f, OnList: listed, Review: !listed && f.ToReview(today)})
	}
	slices.SortStableFunc(shelves, func(a, b Shelf) int {
		return cmp.Or(
			cmp.Compare(slices.Index(statusOrder, a.Status), slices.Index(statusOrder, b.Status)),
			cmp.Compare(a.DaysLeft, b.DaysLeft),
			cmp.Compare(a.Item.Name, b.Item.Name))
	})
	return shelves, nil
}

func dated(signals []domain.Signal, itemID string, clock domain.Clock) []domain.DatedSignal {
	var out []domain.DatedSignal
	for _, s := range signals {
		if s.ItemID == itemID {
			out = append(out, domain.DatedSignal{Kind: s.Kind, On: domain.DayOf(s.At, clock.Location())})
		}
	}
	return out
}
