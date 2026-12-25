package domain

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Need is what the household runs out of, whatever the brand, the size and the shop: "croissants".
// Its terms are the beginnings of product names that tell it (ADR 0026).
type Need struct {
	Name  string
	terms []needTerm
}

type needTerm struct {
	words []string
	// department limits the term to those whose name contains it, folded. "" is everywhere. The most
	// precise goes first.
	department string
}

// NewNeed reads a need and its terms, written "steak haché" or "sh @bouch".
func NewNeed(name string, terms []string) (Need, error) {
	name, err := CleanName(name)
	if err != nil {
		return Need{}, err
	}
	n := Need{Name: name}
	for _, written := range terms {
		text, department, bound := strings.Cut(written, "@")
		t := needTerm{words: comparable(text), department: Fold(department)}
		if len(t.words) == 0 {
			return Need{}, Invalid("a term is empty")
		}
		if bound && t.department == "" {
			return Need{}, Invalid("a department is missing after @")
		}
		n.terms = append(n.terms, t)
	}
	return n, nil
}

// Clash gives a term that both needs have for the same departments, "" when there is none.
func (n Need) Clash(other Need) string {
	for _, a := range n.terms {
		for _, b := range other.terms {
			if a.department == b.department && slices.Equal(a.words, b.words) {
				return strings.Join(a.words, " ")
			}
		}
	}
	return ""
}

// Needs is the vocabulary that gives a family to a new product.
type Needs struct{ all []Need }

// MergeNeeds completes the base with the needs of the household. Theirs replaces the one of the same
// name, or removes it when it has no term, and takes its terms from the others.
func MergeNeeds(base, ours []Need) Needs {
	var out Needs
	for _, n := range base {
		if slices.ContainsFunc(ours, func(o Need) bool { return SameName(o.Name, n.Name) }) {
			continue
		}
		kept := Need{Name: n.Name}
		for _, t := range n.terms {
			if !slices.ContainsFunc(ours, func(o Need) bool { return o.takes(t) }) {
				kept.terms = append(kept.terms, t)
			}
		}
		out.all = append(out.all, kept)
	}
	out.all = append(out.all, ours...)
	return out
}

// takes tells whether a term of this need stands for this one in every department where it counts.
func (n Need) takes(t needTerm) bool {
	return slices.ContainsFunc(n.terms, func(o needTerm) bool {
		return slices.Equal(o.words, t.words) && strings.Contains(t.department, o.department)
	})
}

// minCutLetters is the shortest end of a cut label that may stand for a whole word.
const minCutLetters = 4

// sizes are the words that may come before the name of a need: "mini pizza".
var sizes = set("mini", "mn", "maxi", "petit", "petite", "pt", "p'tit", "moyen", "moy", "grand", "grande", "gros", "gro",
	"geant", "lot", "duo", "trio")

// starts gives the places where the name of a need may begin: the first word, and the one after sizes
// and numbers.
func starts(words []string) []int {
	var out []int
	for i, w := range words {
		out = append(out, i)
		if hasLetter(w) && !sizes[w] {
			break
		}
	}
	return out
}

// beginsAt gives the place where these words begin the name, -1 when they do not.
func beginsAt(name, words []string) int {
	for _, at := range starts(name) {
		if len(words) > 0 && len(name)-at >= len(words) && slices.Equal(name[at:at+len(words)], words) {
			return at
		}
	}
	return -1
}

// find gives the name of the need that begins a product name, "" when none does. The longest term wins,
// then the one of the department, then the first in the name. cut is the last word printed when its end may
// be missing: it also stands for a word it begins, unless two needs could be meant.
func (n Needs) find(name []string, department, cut string) string {
	if found := n.match(name, department, beginsAt); found != "" || utf8.RuneCountInString(cut) < minCutLetters {
		return found
	}
	return n.match(name, department, func(name, words []string) int {
		last := len(words) - 1
		at := len(name) - len(words)
		if !slices.Contains(starts(name), at) || !strings.HasPrefix(words[last], name[len(name)-1]) || !slices.Equal(name[at:len(name)-1], words[:last]) {
			return -1
		}
		return at
	})
}

func (n Needs) match(name []string, department string, place func(name, words []string) int) string {
	type found struct {
		need             string
		words, bound, at int
	}
	if len(name) == 0 {
		return ""
	}
	best := found{}
	tied := false
	department = Fold(department)
	for _, need := range n.all {
		for _, t := range need.terms {
			if !strings.Contains(department, t.department) {
				continue
			}
			at := place(name, t.words)
			if at < 0 {
				continue
			}
			f := found{need.Name, len(t.words), len(t.department), at}
			order := cmp.Or(cmp.Compare(f.words, best.words), cmp.Compare(f.bound, best.bound), cmp.Compare(best.at, f.at))
			if order > 0 {
				best, tied = f, false
			} else if order == 0 && f.need != best.need {
				tied = true
			}
		}
	}
	if tied {
		return ""
	}
	return best.need
}
