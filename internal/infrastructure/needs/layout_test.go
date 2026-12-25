package needs

import (
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func TestTheLayoutPlacesEveryNeedOnce(t *testing.T) {
	if _, err := Layout(); err != nil { // refuses a need given twice
		t.Fatal(err)
	}
	aisles, err := parseLayout(layout)
	if err != nil {
		t.Fatal(err)
	}
	needs, err := parse("base", base)
	if err != nil {
		t.Fatal(err)
	}
	var placed []string
	for _, a := range aisles {
		for _, n := range a.Needs {
			placed = append(placed, strings.TrimSpace(n))
		}
	}
	for _, n := range needs {
		if !slices.Contains(placed, n.Name) {
			t.Errorf("%s has no aisle", n.Name)
		}
	}
	for _, name := range placed {
		if !slices.ContainsFunc(needs, func(n domain.Need) bool { return n.Name == name }) {
			t.Errorf("%s is no need", name)
		}
	}
	if len(aisles) != 17 {
		t.Errorf("got %d aisles", len(aisles))
	}
}

func TestAWrongLineOfTheLayoutIsNamed(t *testing.T) {
	for _, line := range []string{"légumes: salade", "0 légumes", "0: salade"} {
		if _, err := parseLayout("# ours\n" + line); err == nil || !strings.Contains(err.Error(), "line 2") {
			t.Errorf("%q: got %v", line, err)
		}
	}
}
