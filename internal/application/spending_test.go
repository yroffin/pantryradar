package application

import (
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

// spendingHouse buys on day 100, and long before.
func spendingHouse() *house {
	bought := func(n int, lines ...domain.Line) domain.Receipt {
		r := receipt(n)
		for _, l := range lines {
			r.Lines = append(r.Lines, l)
			r.TotalCents += l.AmountCents
		}
		return r
	}
	line := func(department, label string, cents int) domain.Line {
		return domain.Line{Department: department, Label: label, AmountCents: cents, Quantity: 1}
	}
	h := newHouse(100,
		bought(5, line("EPICERIE", "CAFE", 9999), line("EPICERIE", "CAFE", 1)),
		bought(90, line("PROMO", "CAFE", 500), line("EPICERIE", "PATES", 200), line("EPICERIE", "THON", 70)),
		bought(98, line("", "SEL", 60), line("", "SAC", 10), line("Épicerie", "SAC", 20)))
	h.items = []domain.Item{{ID: "cafe", Name: "café"}, {ID: "pates", Name: "pâtes"}, {ID: "riz", Name: "riz"}}
	h.products = []domain.Product{{ID: "p1", Name: "café", ItemID: "cafe"}, {ID: "p2", Name: "pâtes", ItemID: "pates"}}
	h.labels = map[string]string{"CAFE": "p1", "PATES": "p2", "SAC": ""}
	return h
}

func (h *house) spending(t *testing.T) Spending {
	t.Helper()
	o, err := h.insights.Overview(ctx)
	must(t, err)
	total := 0
	for _, p := range o.Spending.Places {
		inside := p.UnsortedCents + p.IgnoredCents
		for _, f := range p.Families {
			inside += f.AmountCents
		}
		if inside != p.AmountCents {
			t.Errorf("%q does not add up: %+v", p.Name, p)
		}
		total += p.AmountCents
	}
	if total != 860 || o.Spending.AmountCents != total {
		t.Errorf("every line of the 90 days counts once: %d, %d", total, o.Spending.AmountCents)
	}
	return o.Spending
}

func TestSpendingFollowsTheUsualDepartment(t *testing.T) {
	places := spendingHouse().spending(t).Places
	if len(places) != 2 {
		t.Fatalf("got %+v", places)
	}
	// The coffee of a promotion counts with its jar, and one name makes one place.
	first, last := places[0], places[1]
	if domain.Fold(first.Name) != "epicerie" || first.AmountCents != 790 || first.UnsortedCents != 70 || first.IgnoredCents != 20 {
		t.Errorf("got %+v", first)
	}
	if len(first.Families) != 2 || first.Families[0] != (FamilySpend{ItemID: "cafe", Name: "café", AmountCents: 500}) || first.Families[1].ItemID != "pates" {
		t.Errorf("the largest family goes first: %+v", first.Families)
	}
	if last.Name != "" || last.UnsortedCents != 60 || last.IgnoredCents != 10 || len(last.Families) != 0 {
		t.Errorf("without department: %+v", last)
	}
}

func TestSpendingFollowsTheMap(t *testing.T) {
	h := spendingHouse()
	h.aisles = []domain.Aisle{{ID: "a1", Name: "petit déjeuner"}, {ID: "a2", Name: "épicerie"}}
	h.items[0].AisleID = "a1"
	places := h.spending(t).Places
	if len(places) != 3 || places[0].Name != "petit déjeuner" || places[0].AmountCents != 500 {
		t.Fatalf("got %+v", places)
	}
	// The aisle gives its name to the department.
	if places[1].Name != "épicerie" || places[1].AmountCents != 290 {
		t.Errorf("got %+v", places[1])
	}
	h.items[0].AisleID = "a2"
	if places = h.spending(t).Places; len(places) != 2 || places[0].AmountCents != 790 {
		t.Errorf("past purchases follow a move: %+v", places)
	}
}

func TestSpendingStandsWhereTheJarsStand(t *testing.T) {
	h := spendingHouse()
	h.aisles = []domain.Aisle{{ID: "a1", Name: "petit déjeuner"}}
	h.items[1].AisleID = "a1"
	where := map[string]string{}
	for _, p := range h.spending(t).Places {
		for _, f := range p.Families {
			where[f.ItemID] = domain.Fold(p.Name)
		}
	}
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	for _, s := range shelves {
		jar := s.Aisle.Name
		if jar == "" {
			jar = s.Department
		}
		if place, spent := where[s.Item.ID]; spent && place != domain.Fold(jar) {
			t.Errorf("%s: spent in %q, jar in %q", s.Item.Name, place, jar)
		}
	}
	if len(where) != 2 {
		t.Errorf("only what was bought counts: %v", where)
	}
}
