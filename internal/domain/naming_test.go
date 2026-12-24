package domain

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNamesReadInLabels(t *testing.T) {
	for _, tt := range []struct{ label, department, product, family, toCheck string }{
		{"BEURRE DX PLAQ.250G", "LAITS ET DERIVES", "beurre doux 250g", "beurre", ""},
		{"CR.UHT ENT.30% 2X25CL", "LAITS ET DERIVES", "crème entière 30% 2x25cl", "crème", ""},
		{"OEUFS PL.AIR X12           (T)", "OEUFS", "œufs plein air x12", "œufs", ""},
		{"SAUCE POIVRE 120G MARQUE", "BOUCH.LS", "sauce poivre marque 120g", "sauce poivre", ""},
		{"GRATIN DAUPH.400G", "TRAITEUR", "gratin dauph 400g", "gratin", "dauph"},
		{"LAIT 1/2 ECR.UHT 6X1L", "LAITS ET DERIVES", "lait demi-écrémé 6x1l", "lait", ""},
		{"PAIN AU LAIT MARQUE X10 350G", "BOULANGERIE", "pain au lait marque x10 350g", "pain au lait", ""},
		{"2 X STEACK *** A GRILLER", "BOUCHERIE", "steak à griller x2", "steak à griller", ""},
		{"BAVETTE A GRILLER", "BOUCHERIE", "bavette à griller", "bavette", ""},
		{"0° BIERE BLONDE 6X25CL", "BIERES", "0° bière blonde 6x25cl", "bière", ""},
		// An abbreviation with several meanings follows the department.
		{"ROQ.AOP PART 100G", "FROMAGE LS", "roquefort aop part 100g", "roquefort", ""},
		{"ROQ.SACH.100G", "LEGUMES", "roquette 100g", "roquette", ""},
		{"ROQ.SACH.100G", "DIVERS", "roq 100g", "roq", "roq"},
		// Two brands, two products.
		{"MOUTARDE DIJON UNE 370G", "EPICERIE", "moutarde dijon une 370g", "moutarde", ""},
		{"MOUTARDE DIJON DEUX 370G", "EPICERIE", "moutarde dijon deux 370g", "moutarde", ""},
		{"SAUCE 3 POIVRES 120G", "BOUCH.LS", "sauce 3 poivres 120g", "sauce 3 poivres", ""},
		{"PAIN A L'EPEAUTRE 350G", "BOULANGERIE", "pain à l'épeautre 350g", "pain à l'épeautre", ""},
		{"EMMENTAL RAPE 29%MG 200G", "FROMAGE LS", "emmental râpé 29% 200g", "emmental", ""},
		{"TIRAMISU X2+1 OFFERT", "ULTRA FRAIS", "tiramisu x2", "tiramisu", ""},
		{"CHOUCROUTE EN SEAU 1KG", "TRAITEUR", "choucroute 1kg", "choucroute", ""},
		// Sold by weight.
		{"CLEMENTINE KG", "", "clementine", "clementine", ""},
		{"1KG CROQ MIX CHIEN", "", "croq mix chien 1kg", "croq", ""},
		// Nothing to name.
		{"PLAQ.250G (T)", "DIVERS", "", "", ""},
		{"X12 30%", "DIVERS", "", "", ""},
	} {
		read := ReadLabel(tt.label, tt.department)
		if got := read.String(); got != tt.product || strings.Join(read.ToCheck, " ") != tt.toCheck {
			t.Errorf("%s: got %q, to check %v", tt.label, got, read.ToCheck)
		}
		if got := (NewCatalog(nil, nil, nil)).Suggest(tt.label, tt.department, false); got.Product != tt.product || len(got.Similar) != 0 {
			t.Errorf("%s: suggested %+v", tt.label, got)
		}
		if got := FamilyName(tt.product); got != tt.family {
			t.Errorf("%s: family %q", tt.label, got)
		}
	}
}

func TestQuantitiesAndContents(t *testing.T) {
	for printed, want := range map[string]struct {
		quantity string
		content  Content
	}{
		"250G":       {"250g", Content{Grams: 250}},
		"1,5L":       {"1,5l", Content{Millilitres: 1500}},
		"X12":        {"x12", Content{Pieces: 12}},
		"2X25CL":     {"2x25cl", Content{Pieces: 2, Millilitres: 500}},
		"BK6X20CL":   {"6x20cl", Content{Pieces: 6, Millilitres: 1200}},
		"250 ML":     {"250ml", Content{Millilitres: 250}},
		"X6 300G":    {"x6 300g", Content{Pieces: 6, Grams: 300}},
		"6X1,5L":     {"6x1,5l", Content{Pieces: 6, Millilitres: 9000}},
		"+/-150G":    {"150g", Content{Grams: 150}},
		"1,4K":       {"1,4kg", Content{Grams: 1400}},
		"31,7%100G":  {"100g", Content{Grams: 100}},
		"STX3 76,5G": {"x3 76,5g", Content{Pieces: 3, Grams: 76.5}},
	} {
		read := ReadLabel("PRODUIT "+printed, "")
		if read.Quantity != want.quantity {
			t.Errorf("%s: got %q", printed, read.Quantity)
		}
		// The content is read in the name, whoever typed it.
		if got := ContentOf(read.String()); got != want.content {
			t.Errorf("%s: got %+v", printed, got)
		}
	}
	if got := ContentOf("beurre de table"); got != (Content{}) {
		t.Errorf("got %+v", got)
	}
}

func TestALongNameKeepsItsQuantity(t *testing.T) {
	for _, label := range []string{strings.Repeat("PRODUIT ", 12) + "2X25CL", strings.Repeat("A", 90) + " 250G"} {
		name := ReadLabel(label, "").String()
		if utf8.RuneCountInString(name) > MaxNameLength || !strings.HasSuffix(name, " 2x25cl") && !strings.HasSuffix(name, " 250g") {
			t.Errorf("got %q", name)
		}
	}
}

func TestCleanName(t *testing.T) {
	got, err := CleanName("  Œufs   X6 ")
	if err != nil || got != "œufs x6" {
		t.Errorf("got %q, %v", got, err)
	}
	if !SameName("Œufs", "OEUFS") || !SameName("Crème", "creme") || SameName("œufs x6", "œufs x12") {
		t.Error("names are compared whatever the case and the accents")
	}
}

func TestSuggestFromWhatIsFollowed(t *testing.T) {
	const dairy = "LAITS ET DERIVES"
	c := NewCatalog(
		[]Product{{"p1", "beurre de table 250g", "f1"}, {"p2", "œufs x6", "f2"}, {"p3", "sauce soja 150ml", "f3"}},
		[]Item{{ID: "f1", Name: "beurre"}, {ID: "f2", Name: "œufs"}, {ID: "f3", Name: "sauce soja"}, {ID: "f4", Name: "crème"}},
		[]SortedLabel{{"BEURRE DX PLAQ.250G", dairy, "p1"}, {"OEUFS X6", "OEUFS", "p2"}, {"SAC", "DIVERS", ""}})
	for _, tt := range []struct {
		label, product, family string
		similar                []Followed
	}{
		{"BEURRE DX PLAQ.250G (T)", "beurre de table 250g", "beurre", nil},
		{"BEURRE DX PLAQ.500G", "beurre doux 500g", "beurre", []Followed{{"beurre de table 250g", "beurre"}}},
		{"OEUFS X12", "œufs x12", "œufs", []Followed{{"œufs x6", "œufs"}}},
		{"SAUCE POIVRE 120G", "sauce poivre 120g", "laits et derives", []Followed{{"sauce soja 150ml", "sauce soja"}}},
		{"CREME ENT.25CL", "crème entière 25cl", "crème", nil},
		// An ignored label suggests nothing.
		{"SAC X2", "sac x2", "laits et derives", nil},
	} {
		got := c.Suggest(tt.label, dairy, false)
		if got.Product != tt.product || got.Family != tt.family || !slices.Equal(got.Similar, tt.similar) {
			t.Errorf("%s: got %+v", tt.label, got)
		}
	}
}

func TestTheDepartmentIsTheFirstFamily(t *testing.T) {
	const butter, dairy = "BEURRE DX PLAQ.250G", "LAITS ET DERIVES"
	for _, tt := range []struct{ label, department, existing, family string }{
		{butter, dairy, "", "laits et derives"},
		{butter, dairy, "beurre", "beurre"},
		{butter, dairy, "laits et dérivés", "laits et dérivés"},
		{"SAUCE POIVRE 120G MARQUE", "BOUCH.LS (UVCI)", "", "bouch.ls (uvci)"},
		{butter, "", "", "beurre"},
		// Too long for a name.
		{butter, strings.Repeat("RAYON ", 12), "", "beurre"},
		// Without any word, nothing is suggested.
		{"PLAQ.250G (T)", dairy, "", ""},
	} {
		var families []Item
		if tt.existing != "" {
			families = []Item{{ID: "f", Name: tt.existing}}
		}
		if got := NewCatalog(nil, families, nil).Suggest(tt.label, tt.department, false); got.Family != tt.family {
			t.Errorf("%s in %q with %q: got %q", tt.label, tt.department, tt.existing, got.Family)
		}
	}
}

func TestTheFamilyFollowsTheSameProductInAnotherSize(t *testing.T) {
	c := NewCatalog([]Product{{"p", "gouda jeune 200g", "f"}}, []Item{{ID: "f", Name: "fromage à croque"}, {ID: "g", Name: "gouda"}}, nil)
	if got := c.Suggest("GOUDA JEUNE 400G", "FROMAGE LS", false); got.Family != "fromage à croque" {
		t.Errorf("another size: got %+v", got)
	}
	if got := c.Suggest("GOUDA JEUNE 200G", "FROMAGE LS", false); got.Family != "fromage à croque" {
		t.Errorf("the same product: got %+v", got)
	}
}
