package domain

import (
	"slices"
	"testing"
)

func bought(on int, product, name string, grams int) ProductPurchase {
	return ProductPurchase{On: Day(on), ProductID: product, Content: ContentOf(name), Quantity: 1, WeightGrams: grams}
}

func quantities(purchases []Purchase) []float64 {
	var out []float64
	for _, p := range purchases {
		out = append(out, p.Quantity)
	}
	return out
}

func TestSizesAddUp(t *testing.T) {
	packs := InPacks([]ProductPurchase{bought(0, "12", "œufs x12", 0), bought(12, "6", "œufs x6", 0), bought(18, "12", "œufs x12", 0)})
	if got := quantities(packs); !slices.Equal(got, []float64{1, 0.5, 1}) {
		t.Fatalf("got %v", got)
	}
	if days, ok := UnitDays(packs); !ok || days != 12 {
		t.Errorf("a box of 12 lasts 12 days, got %v", days)
	}
}

func TestAFamilyCountsInWhatAllItsPurchasesHave(t *testing.T) {
	for name, tt := range map[string]struct {
		bought []ProductPurchase
		want   []float64
	}{
		"weight before pieces":    {[]ProductPurchase{bought(0, "a", "crêpes x6 300g", 0), bought(1, "a", "crêpes x6 300g", 0), bought(2, "b", "crêpes x12 450g", 0)}, []float64{1, 1, 1.5}},
		"grams and pieces do not": {[]ProductPurchase{bought(0, "a", "pain 400g", 0), bought(1, "b", "pain x8", 0)}, []float64{1, 1}},
		"no quantity":             {[]ProductPurchase{bought(0, "a", "salade", 0), bought(1, "b", "salade 145g", 0)}, []float64{1, 1}},
		"sold by weight":          {[]ProductPurchase{bought(0, "a", "bavette", 400), bought(1, "a", "bavette", 800), bought(2, "a", "bavette", 400)}, []float64{1, 2, 1}},
	} {
		if got := quantities(InPacks(tt.bought)); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", name, got, tt.want)
		}
	}
	if len(InPacks(nil)) != 0 || UsualProduct(nil) != "" {
		t.Error("nothing bought, nothing counted")
	}
}

func TestOneProductCountsAsBefore(t *testing.T) {
	var lines []ProductPurchase
	for i, q := range []int{1, 2, 1} {
		p := bought(i*20, "a", "beurre 250g", 0)
		p.Quantity = q
		lines = append(lines, p)
	}
	if got := quantities(InPacks(lines)); !slices.Equal(got, []float64{1, 2, 1}) {
		t.Errorf("got %v", got)
	}
}

func TestTheUsualProduct(t *testing.T) {
	lines := []ProductPurchase{bought(0, "a", "", 0), bought(5, "b", "", 0)}
	if got := UsualProduct(lines); got != "b" {
		t.Errorf("the latest wins when equal, got %s", got)
	}
	if got := UsualProduct(append(lines, bought(1, "a", "", 0))); got != "a" {
		t.Errorf("the most bought wins, got %s", got)
	}
}
