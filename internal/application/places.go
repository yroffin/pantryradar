package application

import (
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// places tells where each line of a receipt belongs (ADR 0023, ADR 0029): where the jar of its family stands,
// its aisle, else its usual department. A line without family follows the department printed.
type places struct {
	history *history
	aisles  []domain.Aisle
	loc     *time.Location
	// itemOf gives the family of each product.
	itemOf map[string]domain.Item
	// ofItem keeps the places of the families already asked for.
	ofItem map[string]string
	// names gives one name to those that differ by case or accents only.
	names map[string]string
}

func (h *history) places(items []domain.Item, aisles []domain.Aisle, loc *time.Location) *places {
	p := &places{history: h, aisles: aisles, loc: loc,
		itemOf: make(map[string]domain.Item, len(h.products)), ofItem: map[string]string{}, names: map[string]string{}}
	byID := make(map[string]domain.Item, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	for _, product := range h.products {
		if item, ok := byID[product.ItemID]; ok {
			p.itemOf[product.ID] = item
		}
	}
	// The names do not depend on what is asked first.
	for _, r := range h.receipts {
		for _, l := range r.Lines {
			p.named(domain.Item{}, l.Department)
		}
	}
	return p
}

// named is "" for what has neither aisle nor department.
func (p *places) named(item domain.Item, department string) string {
	if aisle, ok := domain.AisleOf(item, department, p.aisles); ok {
		return aisle.Name
	}
	key := domain.Fold(department)
	if _, known := p.names[key]; !known {
		p.names[key] = department
	}
	return p.names[key]
}

// family is the one of a label, false when it is to sort or ignored.
func (p *places) family(label string) (domain.Item, bool) {
	item, sorted := p.itemOf[p.history.labels[label]]
	return item, sorted
}

// of gives the place of a line.
func (p *places) of(l domain.Line) string {
	item, sorted := p.family(l.Label)
	if !sorted {
		return p.named(domain.Item{}, l.Department)
	}
	place, known := p.ofItem[item.ID]
	if !known {
		place = p.named(item, domain.UsualDepartment(p.history.lines(item.ID, p.loc)))
		p.ofItem[item.ID] = place
	}
	return place
}

// PlaceAmount is what a receipt spent in a place, "" for what has neither aisle nor department.
type PlaceAmount struct {
	Place       string
	AmountCents int
}

// amounts adds up the lines of a receipt by place, in the order the places appear.
func (p *places) amounts(r domain.Receipt) []PlaceAmount {
	out, index := []PlaceAmount{}, map[string]int{}
	for _, l := range r.Lines {
		place := p.of(l)
		// An aisle may have the name of a department, but for the case or the accents.
		key := domain.Fold(place)
		i, seen := index[key]
		if !seen {
			i = len(out)
			index[key] = i
			out = append(out, PlaceAmount{Place: place})
		}
		out[i].AmountCents += l.AmountCents
	}
	return out
}
