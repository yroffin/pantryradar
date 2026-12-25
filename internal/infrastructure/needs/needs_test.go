package needs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func family(needs domain.Needs, label string) string {
	return domain.NewCatalog(nil, nil, nil, needs).Suggest(label, "", false).Family
}

// The base is refused at startup when a name is wrong or when a term is in two needs.
func TestTheBaseIsValid(t *testing.T) {
	needs, err := parse("base", base)
	if err != nil {
		t.Fatal(err)
	}
	if len(needs) < 130 {
		t.Errorf("got %d needs", len(needs))
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	alone, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := family(alone, "SKYR VANILLE 4X100G"); got != "yaourt" {
		t.Errorf("the base alone: got %q", got)
	}
	// As an editor on Windows may save it.
	write(t, dir, "\ufeff# Ours\r\n\r\nskyr: skyr\r\nriz:\r\n")
	ours, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for label, want := range map[string]string{"SKYR VANILLE 4X100G": "skyr", "YAOURT NATURE X4": "yaourt", "RIZ LONG 1KG": "riz long"} {
		if got := family(ours, label); got != want {
			t.Errorf("%s: got %q", label, got)
		}
	}
}

func TestTheDrinksOfLeFourgon(t *testing.T) {
	needs, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for label, want := range map[string]string{
		"Cidre brut [75cl]": "cidre", "Kombucha Gingembre [100cl] - Bio": "kombucha", "Thé Glacé Menthe [100cl]": "thé glacé",
		"Citronnade [100cl]": "citronnade", "Pur jus de pomme [100cl]": "jus de pomme", "Le Cola [100cl]": "cola",
		// A blend is another drink: it is left to a person.
		"Pur jus pomme cassis [100cl]": "pur jus pomme cassis",
	} {
		if got := family(needs, label); got != want {
			t.Errorf("%s: got %q", label, got)
		}
	}
}

func TestAWrongLineStopsTheStartup(t *testing.T) {
	for line, why := range map[string]string{
		"skyr":                          "colon",
		": skyr":                        "name is empty",
		"skyr: skyr | ":                 "term is empty",
		"skyr: skyr @":                  "department is missing",
		"miel: acacia":                  "already in this file",
		"skyr: MIEL":                    `already tells "miel"`,
		"skyr: \xe9":                    "UTF-8",
		strings.Repeat("a", 61) + ": a": "60 characters",
	} {
		dir := t.TempDir()
		write(t, dir, "# Ours\nmiel: miel\n"+line+"\n")
		_, err := Load(dir)
		if err == nil || !strings.Contains(err.Error(), why) || !strings.Contains(err.Error(), filepath.Join(dir, FileName)+", line 3") {
			t.Errorf("%q: got %v", line, err)
		}
	}
}

func write(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}
