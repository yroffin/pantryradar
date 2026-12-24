package application

import (
	"errors"
	"slices"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func (h *house) sort(t *testing.T, label, product, family string) {
	t.Helper()
	_, err := h.sorting.Assign(ctx, label, product, family)
	must(t, err)
}

func (h *house) insight(t *testing.T, item string) ItemInsight {
	t.Helper()
	i := slices.IndexFunc(h.items, func(i domain.Item) bool { return i.Name == item })
	if i < 0 {
		t.Fatalf("no item %s in %v", item, h.items)
	}
	out, err := h.insights.Item(ctx, h.items[i].ID)
	must(t, err)
	return out
}

func TestTwoSizesMakeOneRhythm(t *testing.T) {
	h := newHouse(20, receipt(0, "OEUFS X12"), receipt(12, "OEUFS X6"), receipt(18, "OEUFS X12"))
	h.sort(t, "OEUFS X12", "œufs x12", "œufs")
	h.sort(t, "OEUFS X6", "œufs x6", "œufs")
	i := h.insight(t, "œufs")
	if i.UnitDays != 12 || i.DaysLeft != 10 || len(h.items) != 1 || i.Products[0].Name != "œufs x12" {
		t.Errorf("got %+v", i)
	}
}

func TestTheSameLabelWithAndWithoutTSharesItsPrices(t *testing.T) {
	h := newHouse(50, receipt(0, "BEURRE 250G (T)"), receipt(20, "BEURRE 250G"), receipt(30, "BEURRE 500G"), receipt(40, "BEURRE 250G (T)"))
	h.sort(t, "BEURRE 250G", "beurre de table 250g", "beurre")
	waiting, err := h.sorting.Unsorted(ctx)
	must(t, err)
	if waiting[0].Label != "BEURRE 250G (T)" || waiting[0].Product != "beurre de table 250g" || waiting[1].Product != "beurre 500g" ||
		waiting[1].Family != "beurre" || len(waiting[1].Similar) != 1 {
		t.Fatalf("got %+v", waiting)
	}
	for _, w := range waiting {
		h.sort(t, w.Label, w.Product, w.Family)
	}
	p := h.insight(t, "beurre").Products
	if len(p) != 2 || len(p[0].Prices) != 3 || p[0].Prices[1].Cents != 220 || len(p[0].Labels) != 2 || len(p[1].Prices) != 1 {
		t.Errorf("got %+v", p)
	}
}

func TestAProductKeepsItsFamily(t *testing.T) {
	h := newHouse(10, receipt(1, "A", "B"))
	h.sort(t, "A", "lait 1l", "lait")
	h.sort(t, "B", "LAIT 1L", "autre")
	if len(h.items) != 1 || len(h.products) != 1 {
		t.Errorf("got %v, %v", h.items, h.products)
	}
}

func TestForgetSendsTheLabelsOfAProductBack(t *testing.T) {
	h := newHouse(50, receipt(0, "OEUFS X6"), receipt(20, "OEUFS X6 (T)"), receipt(40, "OEUFS X6"))
	h.sort(t, "OEUFS X6", "œufs x6", "œufs")
	h.sort(t, "OEUFS X6 (T)", "œufs x6", "œufs")
	before, spent := h.insight(t, "œufs"), h.receipts[0].TotalCents

	must(t, h.sorting.Forget(ctx, []string{"OEUFS X6"})) // one label alone: the product stays
	if len(h.products) != 1 || len(h.items) != 1 || len(h.labels) != 1 {
		t.Fatalf("got %v, %v, %v", h.products, h.items, h.labels)
	}
	must(t, h.sorting.Forget(ctx, []string{"OEUFS X6 (T)", "OEUFS X6"}))
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	if len(h.products) != 0 || len(h.items) != 0 || len(h.labels) != 0 || len(shelves) != 0 {
		t.Fatalf("got %v, %v, %v", h.products, h.items, h.labels)
	}
	if len(h.receipts) != 3 || h.receipts[0].TotalCents != spent {
		t.Error("receipts must not change")
	}
	h.sort(t, "OEUFS X6", "œufs x6", "œufs")
	h.sort(t, "OEUFS X6 (T)", "œufs x6", "œufs")
	after := h.insight(t, "œufs")
	if after.UnitDays != before.UnitDays || len(after.Products[0].Prices) != 3 {
		t.Errorf("got %+v, want %+v", after, before)
	}
	if err := h.sorting.Forget(ctx, []string{"OEUFS X6", "INCONNU"}); !errors.Is(err, domain.ErrNotFound) || len(h.labels) != 2 {
		t.Errorf("a label never printed refuses all: %v", err)
	}
	if err := h.sorting.Forget(ctx, nil); err == nil {
		t.Error("nothing to forget must be refused")
	}
}

func TestForgetKeepsAFamilyInWhichSomeonePutSomething(t *testing.T) {
	for name, touch := range map[string]func(h *house, id string){
		"list":     func(h *house, id string) { must(t, h.shopping.Add(ctx, id)) },
		"signal":   func(h *house, id string) { must(t, h.shopping.Tell(ctx, id, domain.SignalStillHave)) },
		"kind":     func(h *house, _ string) { h.items[0].Kind = domain.KindAlways },
		"duration": func(h *house, _ string) { h.items[0].ManualDays = 10 },
	} {
		h := newHouse(10, receipt(1, "MIEL"))
		h.sort(t, "MIEL", "miel 500g", "miel")
		touch(h, h.items[0].ID)
		must(t, h.sorting.Forget(ctx, []string{"MIEL"}))
		if len(h.items) != 1 || len(h.products) != 0 {
			t.Errorf("%s: got %v, %v", name, h.items, h.products)
		}
	}
}

func TestSortingAgainRemovesWhatIsLeftEmpty(t *testing.T) {
	h := newHouse(10, receipt(1, "MIEL"))
	h.sort(t, "MIEL", "miel 50g", "mile")
	h.sort(t, "MIEL", "miel 500g", "miel")
	if len(h.items) != 1 || h.items[0].Name != "miel" || len(h.products) != 1 {
		t.Errorf("got %v, %v", h.items, h.products)
	}
}

func TestAnIgnoredLabelCanComeBack(t *testing.T) {
	h := newHouse(10, receipt(1, "SAC"))
	must(t, h.sorting.Ignore(ctx, "SAC"))
	ignored, err := h.sorting.Ignored(ctx)
	must(t, err)
	if !slices.Equal(ignored, []string{"SAC"}) {
		t.Fatalf("got %v", ignored)
	}
	must(t, h.sorting.Forget(ctx, ignored))
	waiting, err := h.sorting.Unsorted(ctx)
	must(t, err)
	if len(waiting) != 1 {
		t.Errorf("got %v", waiting)
	}
}

func TestTheListShowsAProduct(t *testing.T) {
	h := newHouse(10, receipt(1, "OEUFS X12"), receipt(3, "OEUFS X12", "OEUFS X6"))
	h.sort(t, "OEUFS X12", "œufs x12", "œufs")
	h.sort(t, "OEUFS X6", "œufs x6", "œufs")
	shown := func() string {
		list, err := h.shopping.List(ctx)
		must(t, err)
		if len(list) != 1 || list[0].Item.Name != "œufs" {
			t.Fatalf("got %+v", list)
		}
		return list[0].Product
	}
	must(t, h.shopping.AddByName(ctx, "OEUFS"))
	if got := shown(); got != "œufs x12" {
		t.Errorf("the usual product: got %q", got)
	}
	must(t, h.shopping.AddByName(ctx, "Œufs X6"))
	if got := shown(); got != "œufs x6" {
		t.Errorf("the product asked for: got %q", got)
	}
	h.mail("m", receipt(11, "OEUFS X12"))
	h.scan(t)
	if len(h.entries) != 0 {
		t.Error("any product of the family settles the entry")
	}
}

// waiting gives the suggestion for a label still to sort.
func (h *house) waiting(t *testing.T, label string) Unsorted {
	t.Helper()
	all, err := h.sorting.Unsorted(ctx)
	must(t, err)
	i := slices.IndexFunc(all, func(u Unsorted) bool { return u.Label == label })
	if i < 0 {
		t.Fatalf("%s is not to sort: %+v", label, all)
	}
	return all[i]
}

func TestLabelsOfADepartmentShareItsFamily(t *testing.T) {
	h := newHouse(10, receipt(1, "LAIT 1L", "BEURRE 250G", "MIEL 500G"))
	h.sort(t, "MIEL 500G", "miel 500g", "miel") // corrected by the person
	for _, label := range []string{"LAIT 1L", "BEURRE 250G"} {
		w := h.waiting(t, label)
		if w.Family != "frais" {
			t.Errorf("%s: got %q", label, w.Family)
		}
		h.sort(t, label, w.Product, w.Family)
	}
	if len(h.items) != 2 || h.items[0].Name != "miel" || h.items[1].Name != "frais" || len(h.products) != 3 {
		t.Errorf("got %v, %v", h.items, h.products)
	}
}

func TestTheDepartmentIsThatOfTheLatestPurchase(t *testing.T) {
	older, newer := receipt(1, "LAIT 1L"), receipt(5, "LAIT 1L")
	newer.Lines[0].Department = "CREMERIE"
	h := newHouse(10, older, newer)
	if got := h.waiting(t, "LAIT 1L").Family; got != "cremerie" {
		t.Errorf("got %q", got)
	}
}
