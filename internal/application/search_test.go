package application

import (
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func (h *house) find(t *testing.T, typed string) []FoundPlace {
	t.Helper()
	out, err := NewSearch(fakeReceipts{h.store}, fakeLabels{h.store}, fakeProducts{h.store}, fakeItems{h.store}).Find(ctx, typed)
	must(t, err)
	return out
}

func TestSearchTellsTheJarsOfWhatItFinds(t *testing.T) {
	h := newHouse(10, receipt(1, "PAPIER TOIL. X12", "PAPIER CUISSON", "BEURRE"), receipt(2, "PAPIER TOIL. X12", "PAPIER CADEAU", "PAPIER A4"))
	h.sort(t, "PAPIER TOIL. X12", "papier toilette x12", "hygiène")
	h.sort(t, "PAPIER CUISSON", "papier cuisson", "cuisine")
	must(t, h.sorting.Ignore(ctx, "PAPIER CADEAU"))

	got := h.find(t, "papier")
	if len(got) != 4 {
		t.Fatalf("got %+v", got)
	}
	jar := got[0]
	if jar.Place != PlaceJar || jar.Item.Name != "hygiène" || jar.Item.ID == "" || jar.Count != 2 || jar.AmountCents != 201+202 {
		t.Errorf("got %+v", jar)
	}
	label := jar.Labels[0]
	if label.Product != "papier toilette x12" || len(label.Purchases) != 2 || label.Purchases[0].ReceiptNumber != "r-2" {
		t.Errorf("the newest purchase comes first: %+v", label)
	}
	if got[1].Item.Name != "cuisine" || got[2].Place != PlaceUnsorted || got[2].Labels[0].Label != "PAPIER A4" ||
		got[3].Place != PlaceIgnored || got[3].Labels[0].Label != "PAPIER CADEAU" {
		t.Errorf("got %+v", got[1:])
	}
}

func TestSearchReadsTheNameOfTheProductButNotOfTheJar(t *testing.T) {
	h := newHouse(10, receipt(1, "PQ X12", "SAVON"))
	h.sort(t, "PQ X12", "papier toilette x12", "hygiène")
	h.sort(t, "SAVON", "savon", "papier et hygiène")
	got := h.find(t, "papier")
	if len(got) != 1 || len(got[0].Labels) != 1 || got[0].Labels[0].Label != "PQ X12" {
		t.Errorf("got %+v", got)
	}
}

func TestSearchShowsInvalidatedPurchasesWithoutCountingThem(t *testing.T) {
	h := newHouse(10, receipt(1, "BEURRE"), receipt(2, "BEURRE"))
	must(t, h.archive().Invalidate(ctx, "r-2"))
	got := h.find(t, "beurre")
	if len(got) != 1 || got[0].Count != 1 || got[0].AmountCents != 201 || len(got[0].Labels[0].Purchases) != 2 ||
		!got[0].Labels[0].Purchases[0].Invalidated {
		t.Errorf("got %+v", got)
	}
}

func TestSearchFindsNothing(t *testing.T) {
	h := newHouse(10, receipt(1, "BEURRE"))
	if got := h.find(t, "papier"); got == nil || len(got) != 0 {
		t.Errorf("got %#v", got)
	}
	_, err := NewSearch(fakeReceipts{h.store}, fakeLabels{h.store}, fakeProducts{h.store}, fakeItems{h.store}).Find(ctx, "a")
	if _, invalid := err.(domain.InvalidError); !invalid {
		t.Errorf("got %v", err)
	}
}
