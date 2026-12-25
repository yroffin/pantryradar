package needs

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/yroffin/placard/internal/domain"
)

//go:embed layout.txt
var layout string

// Layout reads the reference layout of a shop (ADR 0028).
func Layout() (domain.Layout, error) {
	aisles, err := parseLayout(layout)
	if err != nil {
		return domain.Layout{}, err
	}
	out, err := domain.NewLayout(aisles)
	if err != nil {
		return domain.Layout{}, fmt.Errorf("layout.txt of the app: %w", err)
	}
	return out, nil
}

// parseLayout reads one aisle per line, "column name: need | need @ department | department". Empty lines and
// those that start with # are left out.
func parseLayout(text string) ([]domain.LayoutAisle, error) {
	var out []domain.LayoutAisle
	for i, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		head, content, found := strings.Cut(line, ":")
		number, name, named := strings.Cut(head, " ")
		column, err := strconv.Atoi(number)
		if !found || !named || err != nil {
			return nil, fmt.Errorf("layout.txt of the app, line %d: want \"column name: need | need @ department\"", i+1)
		}
		needs, departments, _ := strings.Cut(content, "@")
		out = append(out, domain.LayoutAisle{Name: name, Column: column, Needs: list(needs), Departments: list(departments)})
	}
	return out, nil
}

func list(text string) []string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	return strings.Split(text, "|")
}
