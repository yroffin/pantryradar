package application

import (
	"cmp"
	"slices"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// Spending accounts for every line of the receipts of a period.
type Spending struct {
	AmountCents int
	// Places go from the most expensive to the least.
	Places []PlaceSpend
}

// PlaceSpend is what was spent in an aisle of the map, or in a department where nobody drew one.
type PlaceSpend struct {
	// Name is "" for what has neither aisle nor department.
	Name        string
	AmountCents int
	// Families go from the most expensive to the least.
	Families []FamilySpend
	// UnsortedCents went to labels without product yet, IgnoredCents to those set aside.
	UnsortedCents int
	IgnoredCents  int
}

// FamilySpend is what was spent on a family.
type FamilySpend struct {
	ItemID      string
	Name        string
	AmountCents int
}

// spending puts each family where its jar stands: its aisle, else its usual department. A line
// without family follows the department printed.
func (h *history) spending(items []domain.Item, aisles []domain.Aisle, loc *time.Location, counts func(domain.Day) bool) Spending {
	byID := make(map[string]domain.Item, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	itemOf := make(map[string]domain.Item, len(h.products))
	for _, p := range h.products {
		if item, ok := byID[p.ItemID]; ok {
			itemOf[p.ID] = item
		}
	}

	var places []*PlaceSpend
	index := map[string]*PlaceSpend{}
	placeOf := func(item domain.Item, department string) *PlaceSpend {
		name := department
		if aisle, ok := domain.AisleOf(item, department, aisles); ok {
			name = aisle.Name
		}
		key := domain.Fold(name)
		if index[key] == nil {
			index[key] = &PlaceSpend{Name: name, Families: []FamilySpend{}}
			places = append(places, index[key])
		}
		return index[key]
	}

	out := Spending{Places: []PlaceSpend{}}
	families := map[string]int{}
	for _, r := range h.receipts {
		if !counts(domain.DayOf(r.PurchasedAt, loc)) {
			continue
		}
		for _, l := range r.Lines {
			out.AmountCents += l.AmountCents
			productID, known := h.labels[l.Label]
			if item, sorted := itemOf[productID]; sorted {
				families[item.ID] += l.AmountCents
				continue
			}
			place := placeOf(domain.Item{}, l.Department)
			place.AmountCents += l.AmountCents
			if known && productID == "" {
				place.IgnoredCents += l.AmountCents
			} else {
				place.UnsortedCents += l.AmountCents
			}
		}
	}
	for _, item := range items {
		amount, bought := families[item.ID]
		if !bought {
			continue
		}
		place := placeOf(item, domain.UsualDepartment(h.lines(item.ID, loc)))
		place.AmountCents += amount
		place.Families = append(place.Families, FamilySpend{ItemID: item.ID, Name: item.Name, AmountCents: amount})
	}

	for _, p := range places {
		slices.SortFunc(p.Families, func(a, b FamilySpend) int {
			return cmp.Or(cmp.Compare(b.AmountCents, a.AmountCents), cmp.Compare(a.Name, b.Name))
		})
		out.Places = append(out.Places, *p)
	}
	slices.SortFunc(out.Places, func(a, b PlaceSpend) int {
		return cmp.Or(cmp.Compare(b.AmountCents, a.AmountCents), cmp.Compare(a.Name, b.Name))
	})
	return out
}
