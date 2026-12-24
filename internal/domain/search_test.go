package domain

import "testing"

func TestSearchTerms(t *testing.T) {
	for _, c := range []struct {
		typed, text string
		want        bool
	}{
		{"papier", "PAPIER TOILETTE X12", true},
		{"pap toil", "papier toilette", true},
		{"toilette papier", "PAPIER TOILETTE", true},
		{"papiers", "PAPIER TOILETTE", true},
		{"œufs", "OEUF PLEIN AIR", true},
		{"épicé", "SAUCE EPICEE", true},
		{"papier cuisson", "PAPIER TOILETTE", false},
		{"riz", "HORIZON", false},
		{"noix", "NOISETTES", false},
	} {
		terms, err := NewSearchTerms(c.typed)
		if err != nil || terms.Match(c.text) != c.want {
			t.Errorf("%q in %q: want %v, %v", c.typed, c.text, c.want, err)
		}
	}
	for _, typed := range []string{"", " ", "a", "%_"} {
		if _, err := NewSearchTerms(typed); err == nil {
			t.Errorf("%q must be refused", typed)
		}
	}
}
