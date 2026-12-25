package domain

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LayoutAisle is an aisle of the reference layout, with what goes in it (ADR 0028).
type LayoutAisle struct {
	Name string
	// Column is its place in the shop. In a column, the aisles go from top to bottom as listed.
	Column int
	// Needs are the names of the needs that stand there (ADR 0026).
	Needs []string
	// Departments are the beginnings of words that tell its departments: "fromage" for "FROMAGE LS".
	Departments []string
}

// Layout is how a shop is usually laid out. It only feeds proposals.
type Layout struct{ aisles []LayoutAisle }

// NewLayout checks the aisles: a name, a need or a department stands at one place only.
func NewLayout(aisles []LayoutAisle) (Layout, error) {
	names, needs, departments := map[string]bool{}, map[string]bool{}, map[string]bool{}
	once := func(seen map[string]bool, what, text string) error {
		key := Fold(text)
		if key == "" {
			return Invalid("a " + what + " is empty")
		}
		if seen[key] {
			return Invalid("the " + what + " " + key + " is there twice")
		}
		seen[key] = true
		return nil
	}
	var out Layout
	for _, a := range aisles {
		name, err := CleanName(a.Name)
		if err != nil {
			return Layout{}, err
		}
		if a.Column < 0 || a.Column > MaxColumn {
			return Layout{}, Invalid("the column must be between 0 and 99")
		}
		if err := once(names, "aisle", name); err != nil {
			return Layout{}, err
		}
		kept := LayoutAisle{Name: name, Column: a.Column}
		for _, n := range a.Needs {
			if err := once(needs, "need", n); err != nil {
				return Layout{}, err
			}
			kept.Needs = append(kept.Needs, Fold(n))
		}
		for _, d := range a.Departments {
			if err := once(departments, "department", d); err != nil {
				return Layout{}, err
			}
			kept.Departments = append(kept.Departments, Fold(d))
		}
		out.aisles = append(out.aisles, kept)
	}
	return out, nil
}

// ofNeed gives the place in the list of the aisle of a need, -1 without any.
func (l Layout) ofNeed(need string) int {
	return slices.IndexFunc(l.aisles, func(a LayoutAisle) bool { return slices.Contains(a.Needs, Fold(need)) })
}

// ofDepartment gives the place in the list of the aisle of a department, -1 without any. The longest
// beginning found wins, then the first aisle.
func (l Layout) ofDepartment(department string) int {
	best, longest := -1, 0
	department = Fold(department)
	for i, a := range l.aisles {
		for _, d := range a.Departments {
			if len(d) > longest && beginsWord(department, d) {
				best, longest = i, len(d)
			}
		}
	}
	return best
}

// beginsWord tells whether a word of the text begins so.
func beginsWord(text, start string) bool {
	for from := 0; ; {
		at := strings.Index(text[from:], start)
		if at < 0 {
			return false
		}
		before, _ := utf8.DecodeLastRuneInString(text[:from+at])
		if from+at == 0 || !unicode.IsLetter(before) && !unicode.IsDigit(before) {
			return true
		}
		from += at + len(start)
	}
}

// StandingFamily is a family with what tells its place.
type StandingFamily struct {
	Item Item
	// Department is where it is usually bought, "" when not known.
	Department string
	// Need is what it replaces at home, "" when not known.
	Need string
}

// StockProposal is where the families of the reserve could stand. Nothing is placed without a person.
type StockProposal struct {
	// Aisles are those that would receive something: those of the household, then the new ones, without ID.
	Aisles []StockedAisle
	// Unknown are the families that nothing places.
	Unknown []Item
}

// StockedAisle is an aisle with the families proposed for it.
type StockedAisle struct {
	Aisle    Aisle
	Families []ProposedFamily
}

// ProposedFamily is a family of the reserve.
type ProposedFamily struct {
	Item Item
	// OtherAisle is the name of the aisle its department tells, when it is not this one: to check.
	OtherAisle string
}

// alike is how many families of one kind the household must have placed together to be followed.
const alike = 2

// Propose gives a place to the families that stand in the reserve. Those that stand in an aisle only teach where
// the household puts their kind.
func (l Layout) Propose(aisles []Aisle, families []StandingFamily) StockProposal {
	var out StockProposal
	var waiting []StandingFamily
	placed := make([]map[string]int, len(l.aisles)) // for each reference, the families placed in each aisle
	for i := range placed {
		placed[i] = map[string]int{}
	}
	for _, f := range families {
		aisle, stands := AisleOf(f.Item, f.Department, aisles)
		if !stands {
			waiting = append(waiting, f)
		} else if at := l.reference(f); at >= 0 && aisle.ID == f.Item.AisleID {
			placed[at][aisle.ID]++
		}
	}
	homes := make([]Aisle, len(l.aisles))
	for i, reference := range l.aisles {
		homes[i] = home(reference, aisles, placed[i])
	}
	held := map[string][]ProposedFamily{} // by name of aisle
	for _, f := range waiting {
		at := l.reference(f)
		if at < 0 {
			out.Unknown = append(out.Unknown, f.Item)
			continue
		}
		p := ProposedFamily{Item: f.Item}
		if other := l.ofDepartment(f.Department); other >= 0 && homes[other].Name != homes[at].Name {
			p.OtherAisle = homes[other].Name
		}
		held[homes[at].Name] = append(held[homes[at].Name], p)
	}
	for _, a := range aisles {
		if len(held[a.Name]) > 0 {
			out.Aisles = append(out.Aisles, StockedAisle{a, held[a.Name]})
		}
	}
	var added []Aisle
	for _, a := range homes {
		if a.ID == "" && len(held[a.Name]) > 0 {
			added = append(added, a)
		}
	}
	for _, a := range beside(aisles, added) {
		out.Aisles = append(out.Aisles, StockedAisle{a, held[a.Name]})
	}
	return out
}

// reference is the aisle of a family in the layout: that of its need, else that of its department.
func (l Layout) reference(f StandingFamily) int {
	if at := l.ofNeed(f.Need); at >= 0 {
		return at
	}
	return l.ofDepartment(f.Department)
}

// home finds the aisle of the household for one of the layout: that of the same name, else the one where it
// placed the most families of this kind. Without any, it is a new one.
func home(reference LayoutAisle, aisles []Aisle, placed map[string]int) Aisle {
	best, most := Aisle{Name: reference.Name, Column: reference.Column}, alike-1
	for _, a := range aisles {
		if SameName(a.Name, reference.Name) {
			return a
		}
		if placed[a.ID] > most {
			best, most = a, placed[a.ID]
		}
	}
	return best
}

// beside puts new aisles right of the others, without empty column between them.
func beside(aisles, added []Aisle) []Aisle {
	out := slices.Clone(added)
	slices.SortStableFunc(out, func(a, b Aisle) int { return cmp.Compare(a.Column, b.Column) })
	next := 0
	for _, a := range aisles {
		next = max(next, a.Column+1)
	}
	column, last, rank := next-1, -1, map[int]int{}
	for i := range out {
		if out[i].Column != last {
			column, last = column+1, out[i].Column
		}
		out[i].Column = min(column, MaxColumn)
		out[i].Rank = rank[out[i].Column]
		rank[out[i].Column]++
	}
	return out
}
