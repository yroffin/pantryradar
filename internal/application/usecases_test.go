package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

var ctx = context.Background()

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestAReceiptEmptiesTheListOfWhatWasBoughtSince(t *testing.T) {
	h := newHouse(10)
	butter, _ := fakeItems{h.store}.Save(ctx, domain.Item{Name: "beurre", Kind: domain.KindCyclic})
	coffee, _ := fakeItems{h.store}.Save(ctx, domain.Item{Name: "café", Kind: domain.KindCyclic})
	for label, item := range map[string]domain.Item{"BEURRE": butter, "CAFE": coffee} {
		p, _ := fakeProducts{h.store}.Save(ctx, domain.Product{Name: item.Name + " 250g", ItemID: item.ID})
		h.labels[label] = p.ID
	}
	must(t, h.shopping.Add(ctx, butter.ID, ""))
	must(t, h.shopping.Add(ctx, coffee.ID, ""))

	h.mail("old", receipt(3, "BEURRE")) // history: bought before the item was listed
	h.mail("new", receipt(12, "CAFE"))
	h.scan(t)
	list, err := h.shopping.List(ctx)
	must(t, err)
	if len(list) != 1 || list[0].Item.Name != "beurre" {
		t.Errorf("got %+v", list)
	}
}

func TestSortingALabelLateStillSettlesTheList(t *testing.T) {
	h := newHouse(10)
	must(t, h.shopping.AddByName(ctx, "Moutarde"))
	h.mail("m", receipt(12, "MOUTARDE 370G"))
	h.scan(t)
	if len(h.entries) != 1 {
		t.Fatal("the label is not sorted yet: the entry stays")
	}
	_, err := h.sorting.Assign(ctx, "MOUTARDE 370G", "moutarde 370g", "moutarde")
	must(t, err)
	if len(h.entries) != 0 || len(h.items) != 1 {
		t.Errorf("entries %v, items %v", h.entries, h.items)
	}
}

func TestSorting(t *testing.T) {
	h := newHouse(10, receipt(1, "OEUFS", "SAC"), receipt(5, "OEUFS"))
	uses, err := h.sorting.Unsorted(ctx)
	must(t, err)
	if len(uses) != 2 || uses[0].Label != "OEUFS" || uses[0].Count != 2 {
		t.Fatalf("got %+v", uses)
	}
	must(t, h.sorting.Ignore(ctx, "SAC"))
	_, err = h.sorting.Assign(ctx, "OEUFS", "  Œufs  X6 ", "Œufs ")
	must(t, err)
	uses, err = h.sorting.Unsorted(ctx)
	must(t, err)
	if len(uses) != 0 || h.items[0].Name != "œufs" || h.products[0].Name != "œufs x6" {
		t.Errorf("got %+v, %+v", uses, h.items)
	}
	if _, err := h.sorting.Assign(ctx, "INCONNU", "X", "X"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a label never printed must be refused, got %v", err)
	}
	var invalid domain.InvalidError
	if _, err := h.sorting.Assign(ctx, "SAC", " ", "sac"); !errors.As(err, &invalid) {
		t.Errorf("an empty name must be refused, got %v", err)
	}
	if _, err := h.sorting.Assign(ctx, "SAC", "sac cabas", " "); !errors.As(err, &invalid) || len(h.products) != 1 {
		t.Errorf("a product needs a family, got %v", err)
	}
}

func TestTwoLabelsMakeOneRhythm(t *testing.T) {
	h := newHouse(56, receipt(0, "BEURRE A"), receipt(20, "BEURRE B"), receipt(40, "BEURRE A"))
	for _, l := range []string{"BEURRE A", "BEURRE B"} {
		_, err := h.sorting.Assign(ctx, l, l, "Beurre")
		must(t, err)
	}
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	if len(shelves) != 1 || shelves[0].UnitDays != 20 || shelves[0].DaysLeft != 4 || !shelves[0].Review {
		t.Fatalf("got %+v", shelves)
	}
	must(t, h.shopping.Add(ctx, shelves[0].Item.ID, ""))
	shelves, err = h.pantry.Shelves(ctx)
	must(t, err)
	if shelves[0].Review || !shelves[0].OnList {
		t.Error("an item on the list is not reviewed")
	}
}

func TestStillHaveSilencesTheReview(t *testing.T) {
	h := newHouse(56, receipt(0, "BEURRE"), receipt(20, "BEURRE"), receipt(40, "BEURRE"))
	product, err := h.sorting.Assign(ctx, "BEURRE", "beurre 250g", "beurre")
	must(t, err)
	must(t, h.shopping.Tell(ctx, product.ItemID, domain.SignalStillHave))
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	if shelves[0].Review {
		t.Error("must not be proposed again the same day")
	}
	h.clock.now = h.clock.now.Add(6 * 24 * time.Hour)
	shelves, err = h.pantry.Shelves(ctx)
	must(t, err)
	if !shelves[0].Review {
		t.Error("must come back later")
	}
}

func TestBoughtElsewhereLeavesTheList(t *testing.T) {
	h := newHouse(10)
	must(t, h.shopping.AddByName(ctx, "Miel"))
	must(t, h.shopping.AddByName(ctx, "miel"))
	if len(h.items) != 1 || len(h.entries) != 1 {
		t.Fatalf("one name, one item: %+v", h.items)
	}
	must(t, h.shopping.Tell(ctx, h.items[0].ID, domain.SignalBoughtElsewhere))
	if len(h.entries) != 0 {
		t.Error("the entry must go")
	}
	if err := h.shopping.Tell(ctx, "ghost", domain.SignalRanOut); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestListChecks(t *testing.T) {
	h := newHouse(10)
	must(t, h.shopping.AddByName(ctx, "Ail"))
	must(t, h.shopping.AddByName(ctx, "Pain"))
	must(t, h.shopping.SetDone(ctx, h.items[0].ID, true))
	list, err := h.shopping.List(ctx)
	must(t, err)
	if list[0].Item.Name != "pain" || !list[1].Done {
		t.Errorf("checked entries go last: %+v", list)
	}
	if err := h.shopping.SetDone(ctx, "ghost", true); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestOverview(t *testing.T) {
	h := newHouse(100, receipt(0, "A"), receipt(70, "A", "B"), receipt(98, "A"))
	o, err := h.insights.Overview(ctx)
	must(t, err)
	// Over 90 days: 270+270 and 298.
	if o.Receipts != 3 || o.AverageBasketCents != 419 || o.TripsPerMonth != 0.7 || len(o.Months) != 6 {
		t.Errorf("got %+v", o)
	}
	if o.Months[5].Month != "2026-04" || o.Months[5].AmountCents != 298 {
		t.Errorf("last month: %+v", o.Months[5])
	}
	empty, err := newHouse(1).insights.Overview(ctx)
	must(t, err)
	if empty.Receipts != 0 || empty.Since != nil {
		t.Errorf("got %+v", empty)
	}
}

func TestItemInsightFollowsThePriceOfOneProduct(t *testing.T) {
	h := newHouse(50, receipt(0, "BEURRE A"), receipt(20, "BEURRE B"), receipt(40, "BEURRE A"))
	for _, l := range []string{"BEURRE A", "BEURRE B"} {
		_, err := h.sorting.Assign(ctx, l, l, "Beurre")
		must(t, err)
	}
	i, err := h.insights.Item(ctx, h.items[0].ID)
	must(t, err)
	if len(i.Products) != 2 || i.Products[0].Name != "beurre a" || len(i.Products[0].Prices) != 2 || len(i.Products[1].Prices) != 1 || len(i.Products[0].Bought) != 2 {
		t.Errorf("got %+v", i)
	}
}

func TestUpdateItem(t *testing.T) {
	h := newHouse(1)
	must(t, h.shopping.AddByName(ctx, "Pain"))
	i := h.items[0]
	i.Kind = domain.KindAlways
	_, err := h.sorting.Update(ctx, i)
	must(t, err)
	if h.items[0].Kind != domain.KindAlways {
		t.Error("kind not saved")
	}
	i.Kind = "x"
	if _, err := h.sorting.Update(ctx, i); err == nil {
		t.Error("an unknown kind must be refused")
	}
	// Its own name in another case is no conflict; the name of another family is.
	i.Kind = domain.KindAlways
	i.Name = "PAIN"
	_, err = h.sorting.Update(ctx, i)
	must(t, err)
	must(t, h.shopping.AddByName(ctx, "crème"))
	i.Name = "Creme"
	var taken domain.TakenError
	if _, err := h.sorting.Update(ctx, i); !errors.As(err, &taken) || taken.Name != "crème" {
		t.Errorf("got %v", err)
	}
}
