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

func TestScanImportsEachReceiptOnce(t *testing.T) {
	h := newHouse(10)
	h.mail("a", receipt(1, "BEURRE"))
	h.mail("b", receipt(1, "BEURRE")) // the same receipt, sent again
	r, err := h.importer.Scan(ctx)
	must(t, err)
	if r != (ImportResult{Imported: 1, Known: 1}) || len(h.receipts) != 1 {
		t.Errorf("got %+v and %d receipts", r, len(h.receipts))
	}
	h.mailbox.read = nil
	_, err = h.importer.Scan(ctx)
	must(t, err)
	if len(h.mailbox.read) != 0 {
		t.Errorf("read again: %v", h.mailbox.read)
	}
}

func TestScanRecordsUnreadableMailsAndGoesOn(t *testing.T) {
	h := newHouse(10)
	h.mailbox.mails = []domain.Mail{{MessageID: "bad", Raw: []byte("?")}}
	h.mail("good", receipt(1, "BEURRE"))
	r, err := h.importer.Scan(ctx)
	must(t, err)
	if r != (ImportResult{Imported: 1, Failed: 1}) {
		t.Errorf("got %+v", r)
	}
	if h.imports[0].Status != domain.ImportFailed || h.imports[0].Error == "" {
		t.Errorf("the failure must be recorded: %+v", h.imports[0])
	}
}

func TestFailedMailsAreReadAgainByANewReader(t *testing.T) {
	h := newHouse(10)
	h.mailbox.mails = []domain.Mail{{MessageID: "m", Raw: []byte("r-1")}}
	_, err := h.importer.Scan(ctx)
	must(t, err)
	h.reader.receipts["r-1"] = receipt(1, "BEURRE")
	h.mailbox.read = nil
	_, err = h.importer.Scan(ctx)
	must(t, err)
	if len(h.mailbox.read) != 0 {
		t.Error("the same reader must not try again")
	}
	h.reader.version = 2
	r, err := h.importer.Scan(ctx)
	must(t, err)
	if r.Imported != 1 || h.imports[0].Status != domain.ImportDone {
		t.Errorf("got %+v, %+v", r, h.imports[0])
	}
}

func TestScanWithoutMailbox(t *testing.T) {
	h := newHouse(10)
	u := NewImportReceipts(nil, h.reader, fakeReceipts{h.store}, fakeImports{h.store},
		NewSettleList(fakeList{h.store}, fakeReceipts{h.store}, fakeLabels{h.store}), h.clock)
	if _, err := u.Scan(ctx); !errors.Is(err, domain.ErrNoMailbox) {
		t.Errorf("got %v", err)
	}
}

func TestAReceiptEmptiesTheListOfWhatWasBoughtSince(t *testing.T) {
	h := newHouse(10)
	butter, _ := fakeItems{h.store}.Save(ctx, domain.Item{Name: "Beurre", Kind: domain.KindCyclic})
	coffee, _ := fakeItems{h.store}.Save(ctx, domain.Item{Name: "Café", Kind: domain.KindCyclic})
	h.labels["BEURRE"], h.labels["CAFE"] = butter.ID, coffee.ID
	must(t, h.shopping.Add(ctx, butter.ID))
	must(t, h.shopping.Add(ctx, coffee.ID))

	h.mail("old", receipt(3, "BEURRE")) // history: bought before the item was listed
	h.mail("new", receipt(12, "CAFE"))
	_, err := h.importer.Scan(ctx)
	must(t, err)
	list, err := h.shopping.List(ctx)
	must(t, err)
	if len(list) != 1 || list[0].Item.Name != "Beurre" {
		t.Errorf("got %+v", list)
	}
}

func TestSortingALabelLateStillSettlesTheList(t *testing.T) {
	h := newHouse(10)
	must(t, h.shopping.AddByName(ctx, "Moutarde"))
	h.mail("m", receipt(12, "MOUTARDE 370G"))
	_, err := h.importer.Scan(ctx)
	must(t, err)
	if len(h.entries) != 1 {
		t.Fatal("the label is not sorted yet: the entry stays")
	}
	_, err = h.sorting.Assign(ctx, "MOUTARDE 370G", "moutarde")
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
	_, err = h.sorting.Assign(ctx, "OEUFS", "  Œufs  ")
	must(t, err)
	uses, err = h.sorting.Unsorted(ctx)
	must(t, err)
	if len(uses) != 0 || h.items[0].Name != "Œufs" {
		t.Errorf("got %+v, %+v", uses, h.items)
	}
	if _, err := h.sorting.Assign(ctx, "INCONNU", "X"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("a label never printed must be refused, got %v", err)
	}
	var invalid domain.InvalidError
	if _, err := h.sorting.Assign(ctx, "SAC", " "); !errors.As(err, &invalid) {
		t.Errorf("an empty name must be refused, got %v", err)
	}
}

func TestTwoLabelsMakeOneRhythm(t *testing.T) {
	h := newHouse(56, receipt(0, "BEURRE A"), receipt(20, "BEURRE B"), receipt(40, "BEURRE A"))
	for _, l := range []string{"BEURRE A", "BEURRE B"} {
		_, err := h.sorting.Assign(ctx, l, "Beurre")
		must(t, err)
	}
	shelves, err := h.pantry.Shelves(ctx)
	must(t, err)
	if len(shelves) != 1 || shelves[0].UnitDays != 20 || shelves[0].DaysLeft != 4 || !shelves[0].Review {
		t.Fatalf("got %+v", shelves)
	}
	must(t, h.shopping.Add(ctx, shelves[0].Item.ID))
	shelves, err = h.pantry.Shelves(ctx)
	must(t, err)
	if shelves[0].Review || !shelves[0].OnList {
		t.Error("an item on the list is not reviewed")
	}
}

func TestStillHaveSilencesTheReview(t *testing.T) {
	h := newHouse(56, receipt(0, "BEURRE"), receipt(20, "BEURRE"), receipt(40, "BEURRE"))
	item, err := h.sorting.Assign(ctx, "BEURRE", "Beurre")
	must(t, err)
	must(t, h.shopping.Tell(ctx, item.ID, domain.SignalStillHave))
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
	if list[0].Item.Name != "Pain" || !list[1].Done {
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
		_, err := h.sorting.Assign(ctx, l, "Beurre")
		must(t, err)
	}
	i, err := h.insights.Item(ctx, h.items[0].ID)
	must(t, err)
	if i.PriceLabel != "BEURRE A" || len(i.Prices) != 2 || len(i.Bought) != 3 {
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
}
