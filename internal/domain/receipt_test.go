package domain

import (
	"slices"
	"testing"
)

func TestDepartmentsAddUpInPrintedOrder(t *testing.T) {
	r := Receipt{TotalCents: 600, Lines: []Line{
		{Department: "OEUFS", AmountCents: 300, Quantity: 1}, {Department: "DIVERS", AmountCents: 100, Quantity: 2},
		{Department: "OEUFS", AmountCents: 200, Quantity: 3},
	}}
	want := []DepartmentAmount{{"OEUFS", 500}, {"DIVERS", 100}}
	if got := r.Departments(); !slices.Equal(got, want) || r.Pieces() != 6 {
		t.Errorf("got %+v, %d pieces", got, r.Pieces())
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
