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

// spending adds up the lines of a period by place.
func (h *history) spending(items []domain.Item, aisles []domain.Aisle, loc *time.Location, counts func(domain.Day) bool) Spending {
	standing := h.places(items, aisles, loc)
	var places []*PlaceSpend
	index := map[string]*PlaceSpend{}
	out := Spending{Places: []PlaceSpend{}}
	for _, r := range h.receipts {
		if !counts(domain.DayOf(r.PurchasedAt, loc)) {
			continue
		}
		for _, l := range r.Lines {
			name := standing.of(l)
			key := domain.Fold(name)
			if index[key] == nil {
				index[key] = &PlaceSpend{Name: name, Families: []FamilySpend{}}
				places = append(places, index[key])
			}
			place := index[key]
			out.AmountCents += l.AmountCents
			place.AmountCents += l.AmountCents
			if item, sorted := standing.family(l.Label); sorted {
				place.spend(item, l.AmountCents)
			} else if productID, known := h.labels[l.Label]; known && productID == "" {
				place.IgnoredCents += l.AmountCents
			} else {
				place.UnsortedCents += l.AmountCents
			}
		}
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

func (p *PlaceSpend) spend(item domain.Item, cents int) {
	i := slices.IndexFunc(p.Families, func(f FamilySpend) bool { return f.ItemID == item.ID })
	if i < 0 {
		i = len(p.Families)
		p.Families = append(p.Families, FamilySpend{ItemID: item.ID, Name: item.Name})
	}
	p.Families[i].AmountCents += cents
}
