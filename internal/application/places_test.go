package application

import (
	"slices"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

// drinksHouse bought cola in two shops, of which only the first prints departments.
func drinksHouse() *house {
	line := func(department, label string, cents int) domain.Line {
		return domain.Line{Department: department, Label: label, AmountCents: cents, Quantity: 1}
	}
	superU, fourgon := receipt(90), receipt(95)
	superU.Retailer, fourgon.Retailer = domain.RetailerU, domain.RetailerFourgon
	superU.Lines = []domain.Line{line("EPICERIE", "PATES", 200), line("BOISSONS", "COLA U", 300), line("Épicerie", "SAC", 10)}
	fourgon.Lines = []domain.Line{line("", "Cola [1L]", 250), line("", "Kombucha", 400), line("", "Penne", 150), line("", "Cola [1L]", 50)}
	h := newHouse(100, superU, fourgon)
	h.items = []domain.Item{{ID: "cola", Name: "cola"}, {ID: "pates", Name: "pâtes"}}
	h.products = []domain.Product{{ID: "p1", Name: "cola u", ItemID: "cola"}, {ID: "p2", Name: "cola 1l", ItemID: "cola"}, {ID: "p3", Name: "pâtes", ItemID: "pates"}}
	h.labels = map[string]string{"COLA U": "p1", "Cola [1L]": "p2", "PATES": "p3", "Penne": "p3", "SAC": ""}
	return h
}

func (h *house) places(t *testing.T) map[string][]PlaceAmount {
	t.Helper()
	all, err := h.archive().List(ctx)
	must(t, err)
	out := map[string][]PlaceAmount{}
	for _, r := range all {
		sum, lines := 0, 0
		for _, p := range r.Places {
			sum += p.AmountCents
		}
		for _, l := range r.Lines {
			lines += l.AmountCents
		}
		if sum != lines {
			t.Errorf("the places of %s add up to %d, its lines to %d", r.Number, sum, lines)
		}
		out[r.Number] = r.Places
	}
	return out
}

func wantPlaces(t *testing.T, got []PlaceAmount, want ...PlaceAmount) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAFamilyGivesItsDepartmentToEveryShop(t *testing.T) {
	got := drinksHouse().places(t)
	// In the order of the receipt, one name for "EPICERIE" and "Épicerie".
	wantPlaces(t, got["r-90"], PlaceAmount{"EPICERIE", 210}, PlaceAmount{"BOISSONS", 300})
	// Kombucha is to sort: nothing tells where it goes.
	wantPlaces(t, got["r-95"], PlaceAmount{"BOISSONS", 300}, PlaceAmount{"", 400}, PlaceAmount{"EPICERIE", 150})
}

func TestReceiptsFollowTheMapAndTheSorting(t *testing.T) {
	h := drinksHouse()
	h.aisles = []domain.Aisle{{ID: "a1", Name: "Boissons sans alcool"}, {ID: "a2", Name: "épicerie"}}
	h.items[0].AisleID = "a1"
	got := h.places(t)
	wantPlaces(t, got["r-90"], PlaceAmount{"épicerie", 210}, PlaceAmount{"Boissons sans alcool", 300})
	wantPlaces(t, got["r-95"], PlaceAmount{"Boissons sans alcool", 300}, PlaceAmount{"", 400}, PlaceAmount{"épicerie", 150})

	h.labels["Kombucha"] = "p2"
	h.items[1].AisleID = "a1"
	wantPlaces(t, h.places(t)["r-95"], PlaceAmount{"Boissons sans alcool", 850})
}

func TestReceiptsAndSpendingAgree(t *testing.T) {
	h := drinksHouse()
	h.aisles = []domain.Aisle{{ID: "a1", Name: "Boissons sans alcool"}}
	h.items[0].AisleID = "a1"
	sums := map[string]int{}
	for _, places := range h.places(t) {
		for _, p := range places {
			sums[p.Place] += p.AmountCents
		}
	}
	o, err := h.insights.Overview(ctx)
	must(t, err)
	if len(o.Spending.Places) != len(sums) {
		t.Errorf("got %+v and %v", o.Spending.Places, sums)
	}
	for _, p := range o.Spending.Places {
		if sums[p.Name] != p.AmountCents {
			t.Errorf("%q: %d in Habitudes, %d in Tickets", p.Name, p.AmountCents, sums[p.Name])
		}
	}
}

func TestAnInvalidatedReceiptHasPlacesButTellsNone(t *testing.T) {
	h := drinksHouse()
	must(t, h.archive().Invalidate(ctx, "r-90"))
	got := h.places(t)
	// Its lines still have a place when an aisle or a department gives one, but no family learns from it.
	wantPlaces(t, got["r-95"], PlaceAmount{"", 850})
	h.aisles = []domain.Aisle{{ID: "a1", Name: "Boissons sans alcool"}}
	h.items[0].AisleID = "a1"
	wantPlaces(t, h.places(t)["r-90"], PlaceAmount{"", 200}, PlaceAmount{"Boissons sans alcool", 300}, PlaceAmount{"Épicerie", 10})
}

func TestThePageOfAReceiptKeepsWhatIsPrinted(t *testing.T) {
	h := drinksHouse()
	h.aisles = []domain.Aisle{{ID: "a1", Name: "Boissons sans alcool"}}
	h.items[0].AisleID = "a1"
	got, err := h.archive().Get(ctx, "r-90")
	must(t, err)
	if got.Lines[1].Department != "BOISSONS" {
		t.Errorf("got %+v", got.Lines[1])
	}
}
