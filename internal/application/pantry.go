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
	// Products are those bought, the usual one first.
	Products []domain.Product
	// Department is where it is usually bought, as printed, "" when not known.
	Department string
	// Aisle is where it stands on the map. Without ID, it is in the reserve.
	Aisle domain.Aisle
}

// Pantry estimates what is left at home.
type Pantry struct {
	purchases Purchases
	items     domain.Items
	aisles    domain.Aisles
	signals   domain.Signals
	list      domain.ShoppingList
	clock     domain.Clock
}

// NewPantry builds the use case.
func NewPantry(purchases Purchases, items domain.Items, aisles domain.Aisles, signals domain.Signals,
	list domain.ShoppingList, clock domain.Clock) *Pantry {
	return &Pantry{purchases: purchases, items: items, aisles: aisles, signals: signals, list: list, clock: clock}
}

var statusOrder = []domain.Status{domain.StatusLow, domain.StatusOK, domain.StatusUnknown, domain.StatusForgotten}

// Shelves returns every item, what runs out first at the top.
func (u *Pantry) Shelves(ctx context.Context) ([]Shelf, error) {
	h, err := u.purchases.load(ctx)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	aisles, err := u.aisles.List(ctx)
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
		lines := h.lines(item.ID, loc)
		f := domain.NewForecast(item, domain.InPacks(lines), dated(signals, item.ID, u.clock), today)
		listed := slices.ContainsFunc(entries, func(e domain.ListEntry) bool { return e.ItemID == item.ID })
		products := []domain.Product{}
		for _, id := range domain.RankProducts(lines) {
			products = append(products, domain.Product{ID: id, Name: h.productName(id), ItemID: item.ID})
		}
		department := domain.UsualDepartment(lines)
		aisle, _ := domain.AisleOf(item, department, aisles)
		shelves = append(shelves, Shelf{Forecast: f, OnList: listed, Review: !listed && f.ToReview(today),
			Products: products, Department: department, Aisle: aisle})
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
