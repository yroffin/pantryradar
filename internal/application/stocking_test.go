package application

import (
	"errors"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

// stockable is a house with families waiting for an aisle: two of the dairy, one that nothing places.
func stockable(t *testing.T) *house {
	t.Helper()
	h := newHouse(56, receipt(0, "BEURRE", "LAIT", "MYSTERE"))
	h.sort(t, "BEURRE", "beurre 250g", "à tartiner")
	h.sort(t, "LAIT", "lait 1l", "lait")
	h.sort(t, "MYSTERE", "mystère", "mystère")
	return h
}

// accept takes the whole proposal, as it is.
func (h *house) accept(t *testing.T) []string {
	t.Helper()
	p, err := h.stocking.Propose(ctx)
	must(t, err)
	var chosen []ChosenAisle
	for _, a := range p.Aisles {
		c := ChosenAisle{Aisle: a.Aisle}
		for _, f := range a.Families {
			c.ItemIDs = append(c.ItemIDs, f.Item.ID)
		}
		chosen = append(chosen, c)
	}
	created, err := h.stocking.Stock(ctx, chosen)
	must(t, err)
	return created
}

func TestTheReserveGoesInTheShopAtOnce(t *testing.T) {
	h := stockable(t)
	p, err := h.stocking.Propose(ctx)
	must(t, err)
	if len(h.aisles) != 0 || h.shelf(t, "lait").Aisle.ID != "" {
		t.Fatal("a proposal writes nothing")
	}
	if len(p.Aisles) != 1 || len(p.Aisles[0].Families) != 2 || len(p.Unknown) != 1 || p.Unknown[0].Name != "mystère" {
		t.Fatalf("got %+v", p)
	}
	created := h.accept(t)
	if len(created) != 1 || h.shelf(t, "lait").Aisle.Name != "crèmerie" || h.shelf(t, "à tartiner").Item.AisleID != created[0] {
		t.Errorf("got %v, %+v", created, h.items)
	}
	if h.shelf(t, "mystère").Aisle.ID != "" {
		t.Error("what nothing places stays in the reserve")
	}
	p, err = h.stocking.Propose(ctx)
	must(t, err)
	if len(p.Aisles) != 0 || len(p.Unknown) != 1 {
		t.Errorf("nothing is left to propose, got %+v", p)
	}
}

func TestUsedAgainItFollowsTheAislesRenamed(t *testing.T) {
	h := stockable(t)
	fresh := h.accept(t)[0]
	must(t, h.arranging.Update(ctx, domain.Aisle{ID: fresh, Name: "frigo", Column: 3}))
	h.receipts = append(h.receipts, receipt(10, "LAIT RIBOT"))
	h.sort(t, "LAIT RIBOT", "lait ribot 1l", "ribot")
	if created := h.accept(t); len(created) != 0 {
		t.Errorf("got %v", created)
	}
	if got := h.shelf(t, "ribot").Aisle; got.ID != fresh || got.Name != "frigo" || got.Column != 3 || len(h.aisles) != 1 {
		t.Errorf("got %+v", h.aisles)
	}
}

func TestStockingIsAllOrNothing(t *testing.T) {
	h := stockable(t)
	milk, butter := h.shelf(t, "lait").Item.ID, h.shelf(t, "à tartiner").Item.ID
	cellar, err := h.arranging.Create(ctx, domain.Aisle{Name: "cave"}, []string{butter})
	must(t, err)
	var moved domain.MovedError
	var taken domain.TakenError
	var invalid domain.InvalidError
	one := func(a domain.Aisle, ids ...string) ChosenAisle { return ChosenAisle{Aisle: a, ItemIDs: ids} }
	for name, c := range map[string]struct {
		chosen []ChosenAisle
		is     func(error) bool
	}{
		"left the reserve": {[]ChosenAisle{one(domain.Aisle{Name: "x"}, milk), one(domain.Aisle{Name: "y"}, butter)},
			func(err error) bool { return errors.As(err, &moved) && moved.Name == "à tartiner" }},
		"name taken":    {[]ChosenAisle{one(domain.Aisle{Name: "CAVE"}, milk)}, func(err error) bool { return errors.As(err, &taken) && taken.Name == "cave" }},
		"name twice":    {[]ChosenAisle{one(domain.Aisle{Name: "x"}, milk), one(domain.Aisle{Name: "X"}, h.shelf(t, "mystère").Item.ID)}, func(err error) bool { return errors.As(err, &taken) }},
		"family twice":  {[]ChosenAisle{one(domain.Aisle{Name: "x"}, milk, milk)}, func(err error) bool { return errors.As(err, &invalid) }},
		"no family":     {[]ChosenAisle{one(domain.Aisle{Name: "x"})}, func(err error) bool { return errors.As(err, &invalid) }},
		"nothing":       {nil, func(err error) bool { return errors.As(err, &invalid) }},
		"out of map":    {[]ChosenAisle{one(domain.Aisle{Name: "x", Column: 100}, milk)}, func(err error) bool { return errors.As(err, &invalid) }},
		"unknown":       {[]ChosenAisle{one(cellar, "ghost")}, func(err error) bool { return errors.Is(err, domain.ErrNotFound) }},
		"unknown aisle": {[]ChosenAisle{one(domain.Aisle{ID: "ghost"}, milk)}, func(err error) bool { return errors.Is(err, domain.ErrNotFound) }},
	} {
		if _, err := h.stocking.Stock(ctx, c.chosen); !c.is(err) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if len(h.aisles) != 1 || h.shelf(t, "lait").Aisle.ID != "" {
		t.Errorf("nothing must change: %+v", h.aisles)
	}
	// The aisle a person chose, whatever was proposed.
	if _, err := h.stocking.Stock(ctx, []ChosenAisle{one(cellar, milk)}); err != nil || h.shelf(t, "lait").Aisle.ID != cellar.ID {
		t.Errorf("got %v", err)
	}
}
