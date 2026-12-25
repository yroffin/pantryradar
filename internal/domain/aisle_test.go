package domain

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func drawn(aisles []Aisle) string {
	aisles = slices.Clone(aisles)
	slices.SortFunc(aisles, func(a, b Aisle) int { return cmp.Or(a.Column-b.Column, a.Rank-b.Rank) })
	var out []string
	for _, a := range aisles {
		out = append(out, fmt.Sprintf("%s%d%d", a.ID, a.Column, a.Rank))
	}
	return strings.Join(out, " ")
}

func TestPlacingAnAisleMakesRoomInItsColumnOnly(t *testing.T) {
	shop := []Aisle{{ID: "a"}, {ID: "b", Rank: 1}, {ID: "c", Rank: 2}, {ID: "d", Column: 1}}
	for _, c := range []struct {
		name   string
		placed Aisle
		want   string
	}{
		{"new, in the middle", Aisle{ID: "n", Rank: 1}, "a00 n01 b02 c03 d10"},
		{"new, far below", Aisle{ID: "n", Rank: 50}, "a00 b01 c02 n03 d10"},
		{"new column", Aisle{ID: "n", Column: 3}, "a00 b01 c02 d10 n30"},
		{"down its column", Aisle{ID: "a", Rank: 2}, "b00 c01 a02 d10"},
		{"to another column", Aisle{ID: "b", Column: 1}, "a00 c01 b10 d11"},
		{"where it is", Aisle{ID: "b", Rank: 1}, "a00 b01 c02 d10"},
	} {
		if got := drawn(PlaceAisle(shop, c.placed)); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
	if got := drawn(RemoveAisle(shop, "a")); got != "b00 c01 d10" {
		t.Errorf("removed: got %s", got)
	}
	if got := drawn(shop); got != "a00 b01 c02 d10" {
		t.Errorf("the aisles given changed: %s", got)
	}
}

func TestWhereAFamilyStands(t *testing.T) {
	aisles := []Aisle{{ID: "fresh", Name: "frais"}, {ID: "veg", Name: "légumes"}}
	for _, c := range []struct{ name, placed, department, want string }{
		{"placed by hand", "fresh", "LEGUMES", "fresh"},
		{"named like its department", "", "LEGUMES", "veg"},
		{"in no aisle", "", "EAUX", ""},
		{"without department", "", "", ""},
		{"its aisle is gone", "ghost", "", ""},
	} {
		got, ok := AisleOf(Item{AisleID: c.placed}, c.department, aisles)
		if got.ID != c.want || ok != (c.want != "") {
			t.Errorf("%s: got %q", c.name, got.ID)
		}
	}
}
