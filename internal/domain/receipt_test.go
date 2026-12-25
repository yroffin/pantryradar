package domain

import (
	"testing"
)

func TestPiecesAddUpTheQuantities(t *testing.T) {
	r := Receipt{Lines: []Line{{Quantity: 1}, {Quantity: 2}, {Quantity: 3}}}
	if r.Pieces() != 6 {
		t.Errorf("got %d pieces", r.Pieces())
	}
}

func TestOnlyTheLabelsOfLeFourgonLoseTheirBrand(t *testing.T) {
	fourgon := []Retailer{RetailerFourgon}
	for label, want := range map[string]string{
		"Penne [350g] [Le Fourgon]":            "Penne [350g]",
		"Limonade [75cl] - Bio [Marque - Mai]": "Limonade [75cl] - Bio",
		"Gourde 230 ml [Le Fourgon]":           "Gourde 230 ml",
		"Penne [350g]":                         "Penne [350g]", // its size, not a brand
		"[Le Fourgon]":                         "[Le Fourgon]",
	} {
		if got := WithoutBrand(label, fourgon); got != want {
			t.Errorf("%s: got %q", label, got)
		}
		if got := WithoutBrand(label, []Retailer{RetailerU}); got != label {
			t.Errorf("another shop: got %q", got)
		}
	}
}
