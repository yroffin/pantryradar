package domain

import "testing"

func newNeed(t *testing.T, name string, terms ...string) Need {
	t.Helper()
	n, err := NewNeed(name, terms)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func baseNeeds(t *testing.T) []Need {
	return []Need{newNeed(t, "riz", "riz"), newNeed(t, "jambon blanc", "jambon paris", "jambon supérieur"),
		newNeed(t, "jambon cru", "jambon sec"), newNeed(t, "steak haché", "steak haché", "sh @bouch"),
		newNeed(t, "tomates", "tomate"), newNeed(t, "sauce tomate", "sauce tomate"), newNeed(t, "citrons", "citron"),
		newNeed(t, "croissants", "croissant"), newNeed(t, "pain au lait", "pain au lait"), newNeed(t, "pizza", "pizza"),
		newNeed(t, "pain au chocolat", "pain au chocolat"), newNeed(t, "moutarde", "moutarde"), newNeed(t, "mouchoirs", "mouchoir")}
}

func TestTheNeedGivesTheFamily(t *testing.T) {
	c := NewCatalog(nil, nil, nil, MergeNeeds(baseNeeds(t), nil))
	for _, tt := range []struct {
		label, department string
		cut               bool
		family            string
		toCheck           bool
	}{
		// One need, whatever the brand, the size and the shop.
		{"JAMBON PARIS UNE 4T 140G", "CHARCUTERIE", false, "jambon blanc", false},
		{"JAMB.SUP DEUX X6 210G", "", false, "jambon blanc", false},
		// Two needs of one department.
		{"JAMBON SEC UNE 100G", "CHARCUTERIE", false, "jambon cru", false},
		{"MOUTARDE UNE 370G", "EPICERIE", false, "moutarde", false},
		// Only the beginning tells the need, after sizes and numbers.
		{"SALADE DE RIZ", "TRAITEUR", false, "salade de riz", true},
		{"TARTE AU CITRON 400G", "DESSERTS", false, "tarte au citron", true},
		{"SAUCE TOMATE 200G", "EPICERIE", false, "sauce tomate", false},
		{"MINI PIZZA X9 270G", "SURGELE", false, "pizza", false},
		{"2 X STEACK HACHE", "", false, "steak haché", false},
		// A term of one department.
		{"SH UNE 5% 2X125G", "BOUCH.LS (UVCI)", false, "steak haché", false},
		{"SH UNE 5% 2X125G", "PARFUMERIE", false, "sh une 5%", true},
		{"SH UNE 5% 2X125G", "", false, "sh une 5%", true},
		// The end may be cut, from 4 letters, unless it could mean two needs.
		{"320G X8 CROISS", "", true, "croissants", false},
		{"320G X8 CROISS", "", false, "croiss", true},
		{"320G X8 CRO", "", true, "cro", true},
		{"360G PAIN AU CHOCOL", "", true, "pain au chocolat", false},
		{"PAIN AU LAI", "", true, "pain au lai", true},
		{"GRANDE BOITE DE MOUC", "", true, "grande de mouc", true},
		{"370G MOUTA", "", true, "moutarde", false},
	} {
		got := c.Suggest(tt.label, tt.department, tt.cut)
		if got.Family != tt.family || got.FamilyToCheck != tt.toCheck {
			t.Errorf("%s in %q: got %+v", tt.label, tt.department, got)
		}
	}
}

func TestACutWordOfTwoNeedsIsNotGuessed(t *testing.T) {
	c := NewCatalog(nil, nil, nil, MergeNeeds([]Need{newNeed(t, "poisson", "poisson"), newNeed(t, "poissonnière", "poissonniere")}, nil))
	if got := c.Suggest("500G POISS", "", true); got.Family != "poiss" || !got.FamilyToCheck {
		t.Errorf("got %+v", got)
	}
	if got := c.Suggest("500G POISSON", "", true); got.Family != "poisson" {
		t.Errorf("a whole word goes first: got %+v", got)
	}
}

func TestTheFamilyChosenByAPersonIsFollowed(t *testing.T) {
	needs := MergeNeeds(baseNeeds(t), nil)
	families := []Item{{ID: "a", Name: "jambon"}, {ID: "b", Name: "Jambon Blanc"}, {ID: "c", Name: "miel"}}
	products := []Product{{"1", "jambon paris une 4t", "a"}, {"2", "mon jambon", "a"}, {"3", "jambon paris deux 4t", "b"}}
	labels := []SortedLabel{{"JAMB.SUP TROIS 4T", "CHARCUTERIE", "2"}} // a renamed product keeps its need
	c := NewCatalog(products, families, labels, needs)
	for label, want := range map[string]string{
		"JAMBON PARIS QUATRE 4T": "jambon",
		"MIEL ACACIA 500G":       "miel",
		"BONBON MIEL 100G":       "bonbon miel",
	} {
		if got := c.Suggest(label, "", false); got.Family != want {
			t.Errorf("%s: got %+v", label, got)
		}
	}
	// When equal, the name of the need, as the family writes it.
	if got := NewCatalog(products, families, nil, needs).Suggest("JAMBON PARIS QUATRE 4T", "", false); got.Family != "Jambon Blanc" {
		t.Errorf("got %+v", got)
	}
}

func TestOurNeedsCompleteTheBase(t *testing.T) {
	ours := []Need{newNeed(t, "miel", "miel"), newNeed(t, "Tomates", "tomate cerise"), newNeed(t, "riz"),
		newNeed(t, "jambon", "jambon paris"), newNeed(t, "burger", "sh @boucherie")}
	needs := MergeNeeds(baseNeeds(t), ours)
	for _, tt := range []struct{ name, department, need string }{
		{"miel acacia", "", "miel"},                  // added
		{"tomate cerise", "", "tomates"},             // replaced
		{"tomate ronde", "", ""},                     //
		{"riz long", "", ""},                         // removed
		{"jambon paris une", "", "jambon"},           // taken
		{"jambon supérieur une", "", "jambon blanc"}, // left
		{"sh une", "BOUCHERIE", "burger"},            // the most precise department
		{"sh une", "BOUCH.LS", "steak haché"},        //
		{"moutarde une", "", "moutarde"},             // untouched
	} {
		if got := needs.find(comparable(tt.name), tt.department, ""); got != tt.need {
			t.Errorf("%s in %q: got %q", tt.name, tt.department, got)
		}
	}
}

func TestANeedIsRefused(t *testing.T) {
	for _, terms := range [][]string{{"a", " "}, {"250g"}, {"sh @"}} {
		if _, err := NewNeed("steak", terms); err == nil {
			t.Errorf("%q must be refused", terms)
		}
	}
	if _, err := NewNeed("  ", []string{"a"}); err == nil {
		t.Error("a name is needed")
	}
}
