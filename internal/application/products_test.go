package application

import (
	"errors"
	"fmt"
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

func TestEachProductHasItsOwnPurchases(t *testing.T) {
	two := receipt(12, "OEUFS X6", "OEUFS X6 (T)")
	two.Lines[0].Quantity = 2
	h := newHouse(40, receipt(0, "OEUFS X12"), receipt(5, "OEUFS X6"), two, receipt(18, "OEUFS X12"),
		receipt(24, "OEUFS X12"), receipt(30, "OEUFS X12"))
	h.sort(t, "OEUFS X12", "œufs x12", "œufs")
	h.sort(t, "OEUFS X6", "œufs x6", "œufs")
	h.sort(t, "OEUFS X6 (T)", "œufs x6", "œufs")
	i := h.insight(t, "œufs")
	on := func(n int) domain.Day { return domain.DayOf(day(n), h.clock.Location()) }
	x12 := []domain.Purchase{{On: on(0), Quantity: 1}, {On: on(18), Quantity: 1}, {On: on(24), Quantity: 1}, {On: on(30), Quantity: 1}}
	// Packages as bought, not halves of the usual one; two labels of one day add up.
	x6 := []domain.Purchase{{On: on(5), Quantity: 1}, {On: on(12), Quantity: 3}}
	if len(i.Products) != 2 || !slices.Equal(i.Products[0].Bought, x12) || !slices.Equal(i.Products[1].Bought, x6) {
		t.Errorf("got %+v", i.Products)
	}
	if i.Purchases != 6 {
		t.Errorf("the forecast stays that of the family: got %d shopping days", i.Purchases)
	}
}

func TestAWeighedProductIsCountedInItsOwnMedianWeight(t *testing.T) {
	weighed := func(n, grams int) domain.Receipt {
		r := receipt(n, "BANANES")
		r.Lines[0].WeightGrams = grams
		return r
	}
	h := newHouse(40, receipt(0, "POMMES 2KG"), receipt(1, "POMMES 2KG"), receipt(2, "POMMES 2KG"), receipt(3, "POMMES 2KG"),
		weighed(5, 500), weighed(10, 1000), weighed(15, 1500))
	h.sort(t, "POMMES 2KG", "pommes 2kg", "fruits")
	h.sort(t, "BANANES", "bananes", "fruits")
	var got []float64
	for _, b := range h.insight(t, "fruits").Products[1].Bought {
		got = append(got, b.Quantity)
	}
	if want := []float64{0.5, 1, 1.5}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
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
		"list":     func(h *house, id string) { must(t, h.shopping.Add(ctx, id, "")) },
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

func TestLabelsOfADepartmentGoToTheirNeeds(t *testing.T) {
	h := newHouse(10, receipt(1, "LAIT 1L", "BEURRE UNE 250G", "BEURRE DEUX 500G", "MIEL 500G"))
	for label, want := range map[string]string{"LAIT 1L": "lait", "BEURRE UNE 250G": "beurre", "BEURRE DEUX 500G": "beurre"} {
		if w := h.waiting(t, label); w.Family != want || w.FamilyToCheck {
			t.Errorf("%s: got %+v", label, w)
		}
	}
	// No need is known: its own name, to check, never the department.
	if w := h.waiting(t, "MIEL 500G"); w.Family != "miel" || !w.FamilyToCheck {
		t.Errorf("got %+v", w)
	}
}

func TestARenamedFamilyIsFollowed(t *testing.T) {
	h := newHouse(10, receipt(1, "BEURRE UNE 250G", "BEURRE DEUX 500G"))
	h.sort(t, "BEURRE UNE 250G", "beurre une 250g", "beurre")
	item := h.items[0]
	item.Name = "matière grasse"
	_, err := h.sorting.Update(ctx, item)
	must(t, err)
	if got := h.waiting(t, "BEURRE DEUX 500G").Family; got != "matière grasse" {
		t.Errorf("got %q", got)
	}
}

func TestALabelAlreadySortedKeepsItsFamily(t *testing.T) {
	h := newHouse(10, receipt(1, "BEURRE UNE 250G"), receipt(2, "BEURRE UNE 250G"))
	h.sort(t, "BEURRE UNE 250G", "beurre une 250g", "frais")
	left, err := h.sorting.Unsorted(ctx)
	must(t, err)
	if len(left) != 0 || len(h.items) != 1 || h.items[0].Name != "frais" {
		t.Errorf("got %v, %v", left, h.items)
	}
}

func TestTheDepartmentIsThatOfTheLatestPurchase(t *testing.T) {
	older, newer := receipt(1, "ROQ 100G"), receipt(5, "ROQ 100G")
	older.Lines[0].Department, newer.Lines[0].Department = "LEGUMES", "FROMAGE LS"
	h := newHouse(10, older, newer)
	if got := h.waiting(t, "ROQ 100G").Family; got != "roquefort" {
		t.Errorf("got %q", got)
	}
}

func TestABatchIsSortedAtOnce(t *testing.T) {
	h := newHouse(10, receipt(1, "LAIT 1L", "BEURRE 250G", "BEURRE 250G (T)", "MIEL 500G"))
	h.sort(t, "MIEL 500G", "miel 500g", "miel")
	must(t, h.shopping.AddByName(ctx, "Œufs"))
	must(t, h.sorting.AssignAll(ctx, []LabelNames{
		{"LAIT 1L", "Lait 1L", "Crémerie"}, // corrected by the person
		{"BEURRE 250G", "beurre 250g", "cremerie"},
		{"BEURRE 250G (T)", "beurre 250g", "crémerie"},
	}))
	if len(h.items) != 3 || len(h.products) != 3 || len(h.labels) != 4 || h.labels["BEURRE 250G"] != h.labels["BEURRE 250G (T)"] {
		t.Fatalf("got %v, %v, %v", h.items, h.products, h.labels)
	}
	// Undo: what the batch created goes, the rest stays.
	must(t, h.sorting.Forget(ctx, []string{"LAIT 1L", "BEURRE 250G", "BEURRE 250G (T)"}))
	if len(h.items) != 2 || len(h.products) != 1 || len(h.labels) != 1 {
		t.Errorf("got %v, %v, %v", h.items, h.products, h.labels)
	}
}

func TestABatchSettlesTheList(t *testing.T) {
	h := newHouse(10, receipt(1, "OEUFS X6"))
	h.clock.now = day(0)
	must(t, h.shopping.AddByName(ctx, "œufs"))
	must(t, h.sorting.AssignAll(ctx, []LabelNames{{"OEUFS X6", "œufs x6", "œufs"}}))
	if len(h.entries) != 0 {
		t.Errorf("got %v", h.entries)
	}
}

func TestARefusedRowRefusesTheBatch(t *testing.T) {
	good := LabelNames{"LAIT 1L", "lait 1l", "lait"}
	for name, tt := range map[string]struct {
		row  LabelNames
		want domain.Refusal
	}{
		"never printed":  {LabelNames{"INCONNU", "x", "x"}, domain.RefusedUnknown},
		"already sorted": {LabelNames{"MIEL", "autre", "autre"}, domain.RefusedSorted},
		"ignored":        {LabelNames{"SAC", "sac", "sac"}, domain.RefusedSorted},
		"twice":          {good, domain.RefusedSorted},
		"no product":     {LabelNames{"CAFE", " ", "café"}, domain.RefusedName},
		"no family":      {LabelNames{"CAFE", "café", ""}, domain.RefusedName},
		"two families":   {LabelNames{"CAFE", "LAIT 1L", "autre"}, domain.RefusedFamily},
	} {
		h := newHouse(10, receipt(1, "LAIT 1L", "CAFE", "MIEL", "SAC"))
		h.sort(t, "MIEL", "miel", "miel")
		must(t, h.sorting.Ignore(ctx, "SAC"))
		err := h.sorting.AssignAll(ctx, []LabelNames{good, tt.row})
		if want := (domain.LabelError{Label: tt.row.Label, Reason: tt.want}); !errors.Is(err, want) {
			t.Errorf("%s: got %v", name, err)
		}
		if len(h.items) != 1 || len(h.products) != 1 || len(h.labels) != 2 {
			t.Errorf("%s: something was written: %v, %v, %v", name, h.items, h.products, h.labels)
		}
	}
	h := newHouse(10, receipt(1, "A"))
	var invalid domain.InvalidError
	if err := h.sorting.AssignAll(ctx, nil); !errors.As(err, &invalid) {
		t.Errorf("no label: got %v", err)
	}
}

func TestABatchHasNoLimit(t *testing.T) {
	var labels []string
	var batch []LabelNames
	for i := range 200 {
		label := fmt.Sprintf("ARTICLE %d", i)
		labels = append(labels, label)
		batch = append(batch, LabelNames{label, fmt.Sprintf("article %d", i), "divers"})
	}
	h := newHouse(10, receipt(1, labels...))
	must(t, h.sorting.AssignAll(ctx, batch))
	if len(h.labels) != 200 || len(h.products) != 200 || len(h.items) != 1 {
		t.Fatalf("got %d labels, %d products, %d items", len(h.labels), len(h.products), len(h.items))
	}
	must(t, h.sorting.Forget(ctx, labels))
	if len(h.labels) != 0 || len(h.products) != 0 || len(h.items) != 0 {
		t.Errorf("left %d labels, %d products, %d items", len(h.labels), len(h.products), len(h.items))
	}
}

// Two labels of one new product, from two departments, must not refuse the batch as suggested.
func TestANewProductIsSuggestedOneFamily(t *testing.T) {
	first, second := receipt(1, "SH DOUX", "SH DOUX"), receipt(2, "Sh doux")
	first.Lines[0].Department, first.Lines[1].Department = "BOUCHERIE", "BOUCHERIE"
	second.Lines[0].Department = "FRAIS"
	h := newHouse(10, first, second)
	unsorted, err := h.sorting.Unsorted(ctx)
	must(t, err)
	var batch []LabelNames
	for _, l := range unsorted {
		if l.Family != "steak haché" || l.FamilyToCheck { // the one of the most bought
			t.Errorf("%s: got %q", l.Label, l.Family)
		}
		batch = append(batch, LabelNames{l.Label, l.Product, l.Family})
	}
	must(t, h.sorting.AssignAll(ctx, batch))
	if len(h.labels) != 2 || len(h.products) != 1 {
		t.Errorf("got %v, %v", h.labels, h.products)
	}
}

func TestTheProductToOrderIsChosen(t *testing.T) {
	h := newHouse(10, receipt(1, "OEUFS X12", "MIEL"), receipt(3, "OEUFS X12", "OEUFS X6"))
	h.sort(t, "OEUFS X12", "œufs x12", "œufs")
	h.sort(t, "OEUFS X6", "œufs x6", "œufs")
	h.sort(t, "MIEL", "miel 500g", "miel")
	i := h.insight(t, "œufs")
	eggs, x12, x6 := i.Item.ID, i.Products[0].ID, i.Products[1].ID
	honey := h.insight(t, "miel").Products[0].ID
	if i.Listed != "" {
		t.Errorf("nothing is listed yet: got %q", i.Listed)
	}

	var invalid domain.InvalidError
	if err := h.shopping.Add(ctx, eggs, honey); !errors.As(err, &invalid) {
		t.Errorf("a product of another item: got %v", err)
	}
	if err := h.shopping.Add(ctx, eggs, "ghost"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("an unknown product: got %v", err)
	}
	if len(h.entries) != 0 {
		t.Fatalf("a refusal must not change the list: %v", h.entries)
	}

	must(t, h.shopping.Add(ctx, eggs, x6))
	list, err := h.shopping.List(ctx)
	must(t, err)
	if len(list) != 1 || list[0].Product != "œufs x6" || h.insight(t, "œufs").Listed != x6 {
		t.Fatalf("got %+v", list)
	}
	must(t, h.shopping.SetDone(ctx, eggs, true))
	added := h.entries[0].AddedAt
	h.clock.now = day(12)
	must(t, h.shopping.Add(ctx, eggs, ""))
	if h.entries[0].ProductID != x6 {
		t.Errorf("no product given leaves the entry alone: %+v", h.entries)
	}
	must(t, h.shopping.Add(ctx, eggs, x12))
	if want := (domain.ListEntry{ItemID: eggs, ProductID: x12, AddedAt: added, Done: true}); len(h.entries) != 1 || h.entries[0] != want {
		t.Errorf("got %+v, want %+v", h.entries, want)
	}

	must(t, h.shopping.Add(ctx, eggs, x6))
	h.mail("m", receipt(13, "OEUFS X12"))
	h.scan(t)
	if len(h.entries) != 0 {
		t.Error("any product of the family settles the entry")
	}
}

func TestAJarNamesTheProductsBought(t *testing.T) {
	h := newHouse(50, receipt(0, "DOUX"), receipt(10, "DEMI-SEL"), receipt(20, "DEMI-SEL (T)"), receipt(30, "BIO"), receipt(40, "RATE"))
	h.sort(t, "DOUX", "beurre doux 250g", "beurre")
	h.sort(t, "DEMI-SEL", "beurre demi-sel 250g", "beurre")
	h.sort(t, "DEMI-SEL (T)", "beurre demi-sel 250g", "beurre")
	h.sort(t, "BIO", "beurre bio 250g", "beurre")
	h.sort(t, "RATE", "beurre raté 250g", "beurre")
	must(t, fakeReceipts{h.store}.Invalidate(ctx, "r-40"))
	must(t, h.shopping.AddByName(ctx, "miel"))

	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	got := map[string][]string{}
	for _, s := range shelves {
		got[s.Item.Name] = []string{}
		for _, p := range s.Products {
			got[s.Item.Name] = append(got[s.Item.Name], p.Name)
			// What the review sends when it is chosen.
			must(t, h.shopping.Add(ctx, s.Item.ID, p.ID))
			if listed := h.insight(t, s.Item.Name).Listed; listed != p.ID {
				t.Errorf("%s: the list asks for %q, want %q", p.Name, listed, p.ID)
			}
		}
		if s.Products == nil {
			t.Errorf("%s: a list of products is never nil", s.Item.Name)
		}
	}
	// The usual one first, then the latest; two labels of one product count once.
	want := []string{"beurre demi-sel 250g", "beurre bio 250g", "beurre doux 250g"}
	if !slices.Equal(got["beurre"], want) {
		t.Errorf("got %q, want %q", got["beurre"], want)
	}
	if miel, ok := got["miel"]; !ok || len(miel) != 0 {
		t.Errorf("a family without product has an empty list, got %#v", miel)
	}
	var page []string
	for _, p := range h.insight(t, "beurre").Products {
		page = append(page, p.Name)
	}
	if !slices.Equal(page, want) {
		t.Errorf("the page of the family says %q", page)
	}
}

func TestAJarStandsInItsUsualDepartment(t *testing.T) {
	in := func(n int, department string, labels ...string) domain.Receipt {
		r := receipt(n, labels...)
		for i := range r.Lines {
			r.Lines[i].Department = department
		}
		return r
	}
	h := newHouse(400, in(1, "LAITS", "BEURRE"), in(2, "LAITS", "BEURRE", "SEL"), in(3, "LAITS", "BEURRE"),
		in(4, "PROMO", "BEURRE", "SEL"), in(5, "", "RIZ"), in(6, "CAVE", "CIDRE"))
	for label, name := range map[string]string{"BEURRE": "beurre", "SEL": "sel", "RIZ": "riz", "CIDRE": "cidre"} {
		h.sort(t, label, name, name)
	}
	must(t, h.shopping.AddByName(ctx, "miel"))
	check := func(want map[string]string) {
		t.Helper()
		shelves, err := h.pantry.Shelves(ctx)
		must(t, err)
		if len(shelves) != len(want) {
			t.Errorf("got %d jars, want %d", len(shelves), len(want))
		}
		for _, s := range shelves {
			if s.Department != want[s.Item.Name] {
				t.Errorf("%s: got %q, want %q", s.Item.Name, s.Department, want[s.Item.Name])
			}
		}
	}
	// The most frequent, else the latest, however old; "" when none is known.
	check(map[string]string{"beurre": "LAITS", "sel": "PROMO", "riz": "", "cidre": "CAVE", "miel": ""})
	must(t, fakeReceipts{h.store}.Invalidate(ctx, "r-6"))
	check(map[string]string{"beurre": "LAITS", "sel": "PROMO", "riz": "", "cidre": "", "miel": ""})
}

func TestTheShelvesKeepWhatRunsOutFirst(t *testing.T) {
	h := newHouse(31, receipt(0, "LAIT", "BEURRE"), receipt(10, "LAIT"), receipt(15, "BEURRE"),
		receipt(20, "LAIT"), receipt(30, "BEURRE", "CREME"))
	for label, name := range map[string]string{"BEURRE": "beurre", "LAIT": "lait", "CREME": "crème"} {
		h.sort(t, label, name, name)
	}
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	var got []string
	for _, s := range shelves {
		got = append(got, s.Item.Name)
	}
	if want := []string{"lait", "beurre", "crème"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
