package application

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func (h *house) shelf(t *testing.T, family string) Shelf {
	t.Helper()
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	i := slices.IndexFunc(shelves, func(s Shelf) bool { return s.Item.Name == family })
	if i < 0 {
		t.Fatalf("no family %s", family)
	}
	return shelves[i]
}

// arranged is a house with butter and cream in one family of the department FRAIS, and milk alone.
func arranged(t *testing.T) *house {
	t.Helper()
	h := newHouse(56, receipt(0, "BEURRE", "CREME", "LAIT"), receipt(20, "BEURRE"), receipt(40, "BEURRE", "LAIT"))
	h.sort(t, "BEURRE", "beurre 250g", "frais")
	h.sort(t, "CREME", "crème 20cl", "frais")
	h.sort(t, "LAIT", "lait 1l", "lait")
	return h
}

func TestFamiliesStandWhereTheyArePlaced(t *testing.T) {
	h := arranged(t)
	milk := h.shelf(t, "lait").Item.ID
	if h.shelf(t, "lait").Aisle.ID != "" {
		t.Error("without aisle, everything is in the reserve")
	}
	drinks, err := h.arranging.Create(ctx, domain.Aisle{Name: " Boissons "}, []string{milk})
	must(t, err)
	if got := h.shelf(t, "lait").Aisle; got.Name != "boissons" || got.ID != drinks.ID {
		t.Errorf("got %+v", got)
	}
	_, err = h.arranging.Create(ctx, domain.Aisle{Name: "Frais"}, nil)
	must(t, err)
	if h.shelf(t, "frais").Aisle.Name != "frais" || h.shelf(t, "lait").Aisle.Name != "boissons" {
		t.Error("the name of the department only places what nobody placed")
	}
	// Renamed from its own page, a family stays in its aisle.
	_, err = h.sorting.Update(ctx, domain.Item{ID: milk, Name: "lait frais", Kind: domain.KindAlways})
	must(t, err)
	if h.shelf(t, "lait frais").Aisle.ID != drinks.ID {
		t.Error("the family left its aisle")
	}
	must(t, h.arranging.Place(ctx, []string{milk}, ""))
	if h.shelf(t, "lait frais").Item.AisleID != "" {
		t.Error("the family must be nowhere by hand")
	}
}

func TestAislesAreRenamedMovedAndDeleted(t *testing.T) {
	h := arranged(t)
	milk := h.shelf(t, "lait").Item.ID
	fresh, err := h.arranging.Create(ctx, domain.Aisle{Name: "crémerie"}, []string{milk})
	must(t, err)
	drinks, err := h.arranging.Create(ctx, domain.Aisle{Name: "boissons"}, nil)
	must(t, err)
	var taken domain.TakenError
	if _, err := h.arranging.Create(ctx, domain.Aisle{Name: "CREMERIE"}, nil); !errors.As(err, &taken) || taken.Name != "crémerie" {
		t.Errorf("a name is given once, got %v", err)
	}
	if err := h.arranging.Update(ctx, domain.Aisle{ID: drinks.ID, Name: "cremerie"}); !errors.As(err, &taken) {
		t.Errorf("got %v", err)
	}
	must(t, h.arranging.Update(ctx, domain.Aisle{ID: drinks.ID, Name: "eaux", Column: 2, Rank: 9}))
	aisles, err := h.arranging.Aisles(ctx)
	must(t, err)
	if i := slices.IndexFunc(aisles, func(a domain.Aisle) bool { return a.ID == drinks.ID }); aisles[i].Name != "eaux" || aisles[i].Column != 2 || aisles[i].Rank != 0 {
		t.Errorf("got %+v", aisles)
	}
	var invalid domain.InvalidError
	if err := h.arranging.Delete(ctx, fresh.ID); !errors.As(err, &invalid) {
		t.Errorf("an aisle with a family must stay, got %v", err)
	}
	if err := h.arranging.Update(ctx, domain.Aisle{ID: drinks.ID, Name: "eaux", Column: -1}); !errors.As(err, &invalid) {
		t.Errorf("got %v", err)
	}
	must(t, h.arranging.Delete(ctx, drinks.ID))
	for _, err := range []error{h.arranging.Delete(ctx, drinks.ID), h.arranging.Place(ctx, []string{milk}, "ghost"),
		h.arranging.Place(ctx, []string{"ghost"}, fresh.ID)} {
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("got %v", err)
		}
	}
}

func TestAProductTakesItsPurchasesToItsNewFamily(t *testing.T) {
	h := arranged(t)
	old := h.shelf(t, "frais").Item
	must(t, h.shopping.Tell(ctx, old.ID, domain.SignalStillHave))
	must(t, h.shopping.Add(ctx, old.ID, "product beurre 250g"))
	aisle, err := h.arranging.Create(ctx, domain.Aisle{Name: "crémerie"}, nil)
	must(t, err)
	butter, err := h.arranging.Split(ctx, "product beurre 250g", "Beurre", aisle.ID)
	must(t, err)

	if s := h.shelf(t, "beurre"); s.Purchases != 3 || s.UnitDays != 20 || s.Aisle.ID != aisle.ID {
		t.Errorf("got %+v", s)
	}
	if s := h.shelf(t, "frais"); s.Purchases != 1 || !s.OnList || len(s.Products) != 1 {
		t.Errorf("got %+v", s)
	}
	if i := h.insight(t, "beurre"); len(i.Products[0].Prices) != 3 || !slices.Equal(i.Products[0].Labels, []string{"BEURRE"}) {
		t.Errorf("got %+v", i.Products)
	}
	if len(h.signals) != 1 || h.signals[0].ItemID != old.ID {
		t.Error("signals stay with the family")
	}
	list, err := h.shopping.List(ctx)
	must(t, err)
	if len(list) != 1 || list[0].Product != "crème 20cl" || h.insight(t, "frais").Listed != "" {
		t.Errorf("the entry asks for the usual product of its family, got %+v", list)
	}

	// Undone: the new family is gone, and the list asks for the butter again.
	_, err = h.arranging.Join(ctx, "product beurre 250g", old.ID)
	must(t, err)
	list, err = h.shopping.List(ctx)
	must(t, err)
	if slices.ContainsFunc(h.items, func(i domain.Item) bool { return i.ID == butter.ID }) || list[0].Product != "beurre 250g" {
		t.Errorf("got %+v, %+v", h.items, list)
	}
}

func TestAProductRenamedKeepsEverythingButItsQuantity(t *testing.T) {
	h := arranged(t)
	before := h.shelf(t, "frais")
	must(t, h.shopping.Add(ctx, before.Item.ID, "product beurre 250g"))
	must(t, h.arranging.RenameProduct(ctx, "product beurre 250g", " Beurre DOUX 250g "))
	after := h.shelf(t, "frais")
	if after.Purchases != before.Purchases || after.UnitDays != before.UnitDays || len(after.Products) != len(before.Products) {
		t.Errorf("got %+v, want %+v", after, before)
	}
	if !slices.ContainsFunc(after.Products, func(p domain.Product) bool {
		return p.ID == "product beurre 250g" && p.Name == "beurre doux 250g"
	}) {
		t.Errorf("got %+v", after.Products)
	}
	list, err := h.shopping.List(ctx)
	must(t, err)
	if len(list) != 1 || list[0].Product != "beurre doux 250g" {
		t.Errorf("got %+v", list)
	}
	if labels, err := h.sorting.Unsorted(ctx); err != nil || len(labels) != 0 {
		t.Errorf("its labels must stay sorted: %+v, %v", labels, err)
	}
}

func TestAProductNameIsRefused(t *testing.T) {
	h := arranged(t)
	var taken domain.TakenError
	if err := h.arranging.RenameProduct(ctx, "product beurre 250g", "CREME 20cl"); !errors.As(err, &taken) || taken.Name != "crème 20cl" {
		t.Errorf("got %v", err)
	}
	must(t, h.arranging.RenameProduct(ctx, "product beurre 250g", "BEURRE 250G")) // its own name
	var invalid domain.InvalidError
	for _, name := range []string{"  ", strings.Repeat("a", 61)} {
		if err := h.arranging.RenameProduct(ctx, "product beurre 250g", name); !errors.As(err, &invalid) {
			t.Errorf("%q: got %v", name, err)
		}
	}
	if err := h.arranging.RenameProduct(ctx, "ghost", "miel"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestAResetSendsEveryLabelBackToSort(t *testing.T) {
	h := arranged(t)
	milk := h.shelf(t, "lait").Item.ID
	_, err := h.arranging.Create(ctx, domain.Aisle{Name: "boissons"}, []string{milk})
	must(t, err)
	must(t, h.shopping.Add(ctx, milk, ""))
	must(t, h.arranging.Reset(ctx))

	waiting, err := h.sorting.Unsorted(ctx)
	must(t, err)
	if len(waiting) != 3 {
		t.Errorf("got %+v", waiting)
	}
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	if len(shelves) != 0 {
		t.Errorf("got %+v", shelves)
	}
	// The receipts are still there: sorted again, the purchases are back.
	h.sort(t, "BEURRE", "beurre 250g", "beurre")
	if got := h.shelf(t, "beurre").Purchases; got != 3 {
		t.Errorf("got %d purchases", got)
	}
}

func TestAFamilyLeftEmptyGoesUnlessSomethingWasPutInIt(t *testing.T) {
	h := arranged(t)
	milk, fresh := h.shelf(t, "lait").Item.ID, h.shelf(t, "frais").Item.ID
	_, err := h.arranging.Create(ctx, domain.Aisle{Name: "boissons"}, []string{milk})
	must(t, err)
	_, err = h.arranging.Join(ctx, "product lait 1l", fresh)
	must(t, err)
	if len(h.items) != 1 {
		t.Errorf("its aisle does not keep it: %+v", h.items)
	}
	again, err := h.arranging.Split(ctx, "product lait 1l", "lait", "")
	must(t, err)
	must(t, h.shopping.Tell(ctx, again.ID, domain.SignalStillHave))
	_, err = h.arranging.Join(ctx, "product lait 1l", fresh)
	must(t, err)
	if len(h.items) != 2 {
		t.Error("a signal keeps it")
	}
}

func TestMovesRefused(t *testing.T) {
	h := arranged(t)
	fresh := h.shelf(t, "frais").Item.ID
	var taken domain.TakenError
	if _, err := h.arranging.Split(ctx, "product crème 20cl", "LAIT", ""); !errors.As(err, &taken) || taken.Name != "lait" {
		t.Errorf("got %v", err)
	}
	var invalid domain.InvalidError
	if _, err := h.arranging.Split(ctx, "product crème 20cl", " ", ""); !errors.As(err, &invalid) {
		t.Errorf("got %v", err)
	}
	for _, try := range []func() (domain.Item, error){
		func() (domain.Item, error) { return h.arranging.Join(ctx, "ghost", fresh) },
		func() (domain.Item, error) { return h.arranging.Join(ctx, "product lait 1l", "ghost") },
		func() (domain.Item, error) { return h.arranging.Split(ctx, "product lait 1l", "x", "ghost") },
	} {
		if _, err := try(); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("got %v", err)
		}
	}
	if len(h.items) != 2 {
		t.Errorf("nothing must change: %+v", h.items)
	}
}
