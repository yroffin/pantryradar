package domain

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func newLayout(t *testing.T) Layout {
	t.Helper()
	l, err := NewLayout([]LayoutAisle{
		{Name: "Légumes", Column: 0, Needs: []string{"salade"}, Departments: []string{"legume"}},
		{Name: "poissonnerie", Column: 1, Departments: []string{"poisson", "saurisserie"}},
		{Name: "épicerie", Column: 3, Needs: []string{"olives", "riz"}, Departments: []string{"conserves", "sel"}},
		{Name: "vins", Column: 3, Needs: []string{"rosé", "vin rouge", "bulles"}, Departments: []string{"vins"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func standing(name, need, department, aisleID string) StandingFamily {
	return StandingFamily{Item: Item{ID: name, Name: name, AisleID: aisleID}, Need: need, Department: department}
}

// told writes a proposal in short: "vins 1/0 new: bulles, rosé (poissonnerie)".
func told(p StockProposal) []string {
	out := []string{}
	for _, a := range p.Aisles {
		var names []string
		for _, f := range a.Families {
			name := f.Item.Name
			if f.OtherAisle != "" {
				name += " (" + f.OtherAisle + ")"
			}
			names = append(names, name)
		}
		id := a.Aisle.ID
		if id == "" {
			id = "new"
		}
		out = append(out, fmt.Sprintf("%s %d/%d %s: %s", a.Aisle.Name, a.Aisle.Column, a.Aisle.Rank, id, strings.Join(names, ", ")))
	}
	for _, i := range p.Unknown {
		out = append(out, "? "+i.Name)
	}
	return out
}

func check(t *testing.T, got StockProposal, want ...string) {
	t.Helper()
	if !slices.Equal(told(got), want) {
		t.Errorf("got  %q\nwant %q", told(got), want)
	}
}

func TestTheNeedGoesBeforeTheDepartment(t *testing.T) {
	check(t, newLayout(t).Propose(nil, []StandingFamily{
		standing("olives", "olives", "SAURISSERIE LS", ""),
		standing("dos de cabillaud", "", "POISSON FRAIS", ""),
		standing("maïs", "", "CONSERVES DE LEGUMES", ""),
		standing("riz", "riz", "", ""),
		standing("clé usb", "", "INFORMATIQUE", ""),
		standing("mystère", "", "", ""),
	}), "poissonnerie 0/0 new: dos de cabillaud", "épicerie 1/0 new: olives (poissonnerie), maïs, riz", "? clé usb", "? mystère")
}

func TestOnlyTheReserveIsProposed(t *testing.T) {
	aisles := []Aisle{{ID: "a", Name: "RIZ"}, {ID: "b", Name: "divers", Column: 2}}
	check(t, newLayout(t).Propose(aisles, []StandingFamily{
		standing("riz", "riz", "RIZ", ""), // there by its department
		standing("salade", "salade", "", "b"),
		standing("olives", "olives", "", ""),
	}), "épicerie 3/0 new: olives")
}

func TestTheAislesOfTheHouseholdComeFirst(t *testing.T) {
	aisles := []Aisle{{ID: "a", Name: "Cave"}, {ID: "b", Name: "EPICERIE", Rank: 1}, {ID: "c", Name: "divers", Column: 4}}
	l := newLayout(t)
	check(t, l.Propose(aisles, []StandingFamily{
		standing("rosé", "rosé", "", "a"), standing("vin rouge", "vin rouge", "", "a"),
		standing("bulles", "bulles", "", ""), standing("riz", "riz", "", ""), standing("salade", "salade", "", ""),
	}), "Cave 0/0 a: bulles", "EPICERIE 0/1 b: riz", "légumes 5/0 new: salade")
	// One family alone does not tell a habit.
	check(t, l.Propose(aisles, []StandingFamily{standing("rosé", "rosé", "", "a"), standing("bulles", "bulles", "", "")}), "vins 5/0 new: bulles")
	// Both references lead to the same aisle: nothing to check.
	check(t, l.Propose([]Aisle{{ID: "a", Name: "tout"}}, []StandingFamily{
		standing("rosé", "rosé", "", "a"), standing("vin rouge", "vin rouge", "", "a"),
		standing("riz", "riz", "", "a"), standing("olives", "olives", "", "a"),
		standing("bulles", "bulles", "CONSERVES", ""),
	}), "tout 0/0 a: bulles")
}

func TestADepartmentIsReadByItsWords(t *testing.T) {
	l := newLayout(t)
	for department, want := range map[string]int{
		"LEGUMES": 0, "Légumes frais": 0, "CONSERVES DE LEGUMES": 2, "SEL": 2, "VAISSELLE": -1, "PLATS,POISSON": 1, "": -1,
	} {
		if got := l.ofDepartment(department); got != want {
			t.Errorf("%q: got %d, want %d", department, got, want)
		}
	}
}

func TestALayoutSaysEachThingOnce(t *testing.T) {
	for why, aisles := range map[string][]LayoutAisle{
		"the aisle legumes is there twice":    {{Name: "légumes"}, {Name: "LEGUMES"}},
		"the need riz is there twice":         {{Name: "a", Needs: []string{"riz"}}, {Name: "b", Needs: []string{" Riz"}}},
		"the department sel is there twice":   {{Name: "a", Departments: []string{"sel", "SEL"}}},
		"a need is empty":                     {{Name: "a", Needs: []string{" "}}},
		"name is empty":                       {{Name: " "}},
		"the column must be between 0 and 99": {{Name: "a", Column: 100}},
	} {
		if _, err := NewLayout(aisles); err == nil || err.Error() != why {
			t.Errorf("got %v, want %q", err, why)
		}
	}
}

func TestNewAislesMakeRoomForEachOther(t *testing.T) {
	got := AddAisles([]Aisle{{ID: "a", Name: "a"}}, []Aisle{{Name: "b"}, {Name: "c", Rank: 9}, {Name: "d", Column: 1}})
	var places []string
	for _, a := range got {
		places = append(places, fmt.Sprintf("%s %d/%d", a.Name, a.Column, a.Rank))
	}
	if want := []string{"a 0/1", "b 0/0", "c 0/2", "d 1/0"}; !slices.Equal(places, want) {
		t.Errorf("got %q", places)
	}
}

func TestTheNeedOfAFamily(t *testing.T) {
	needs := MergeNeeds([]Need{newNeed(t, "cidre", "cidre"), newNeed(t, "riz", "riz"), newNeed(t, "miel", "miel")}, nil)
	c := NewCatalog([]Product{{"1", "cidre brut", "f"}, {"2", "cidre rosé", "f"}, {"3", "riz long", "f"}, {"4", "riz rond", "g"}}, nil, nil, needs)
	for family, want := range map[Item]string{
		{ID: "f", Name: "à boire"}: "cidre", {ID: "g", Name: "MIEL"}: "miel", {ID: "h", Name: "vide"}: "",
	} {
		if got := c.NeedOf(family); got != want {
			t.Errorf("%s: got %q", family.Name, got)
		}
	}
}
