package domain

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Product is what is bought, with its brand and its quantity: "œufs plein air x12". Prices
// are followed per product.
type Product struct {
	ID   string
	Name string
	// ItemID is its family.
	ItemID string
}

// SortedLabel is a label linked to a product.
type SortedLabel struct {
	Label      string
	Department string
	ProductID  string
}

// Catalog is what the household has named so far.
type Catalog struct {
	products []catalogued
	families []catalogued
	labels   []catalogued
	needs    Needs
	// needOf gives the need of each product that has one, by its ID.
	needOf map[string]string
}

// catalogued is a name ready to be compared. id is that of the product or of the family,
// parent that of the family of a product.
type catalogued struct {
	id, parent, name, folded string
	words                    []string
}

func entry(id, parent, name string) catalogued {
	return catalogued{id, parent, name, Fold(name), comparable(name)}
}

// NewCatalog reads every name once: suggesting for hundreds of labels stays quick.
func NewCatalog(products []Product, families []Item, labels []SortedLabel, needs Needs) Catalog {
	c := Catalog{needs: needs, needOf: map[string]string{}}
	for _, p := range products {
		c.products = append(c.products, entry(p.ID, p.ItemID, p.Name))
	}
	for _, f := range families {
		c.families = append(c.families, entry(f.ID, "", f.Name))
	}
	for _, l := range labels {
		read := entry(l.ProductID, "", ReadLabel(l.Label, l.Department).String())
		c.labels = append(c.labels, read)
		if need := needs.find(read.words, l.Department, ""); need != "" && c.needOf[l.ProductID] == "" {
			c.needOf[l.ProductID] = need
		}
	}
	for _, p := range c.products {
		if need := needs.find(p.words, "", ""); need != "" && c.needOf[p.id] == "" {
			c.needOf[p.id] = need
		}
	}
	return c
}

// NeedOf gives the need of a family: the one of the same name, else the one most of its products have, the first
// by name when equal. It is "" when nothing tells.
func (c Catalog) NeedOf(family Item) string {
	for _, n := range c.needs.all {
		if SameName(n.Name, family.Name) {
			return n.Name
		}
	}
	best, count := "", map[string]int{}
	for _, p := range c.products {
		if need := c.needOf[p.id]; p.parent == family.ID && need != "" {
			count[need]++
		}
	}
	for _, need := range slices.Sorted(maps.Keys(count)) {
		if count[need] > count[best] {
			best = need
		}
	}
	return best
}

// Followed is a product with the name of its family.
type Followed struct {
	Product string
	Family  string
}

// Suggestion is what the app proposes for a label. Nothing is sorted without a person.
type Suggestion struct {
	Product string
	Family  string
	ToCheck []string
	// FamilyToCheck tells that no need was recognised: the family is only the name of the product.
	FamilyToCheck bool
	// Similar lists the products already followed, those of the suggested family first.
	Similar []Followed
}

// Suggest proposes the names of a label. mayBeCut tells that its end may be missing.
func (c Catalog) Suggest(label, department string, mayBeCut bool) Suggestion {
	read := ReadLabel(label, department)
	name := read.String()
	if name == "" {
		return Suggestion{}
	}
	out := Suggestion{Product: name, ToCheck: read.ToCheck}
	if known, ok := c.known(name); ok {
		out.Product, out.Family, out.ToCheck = known.name, c.familyName(known.parent), nil
	} else {
		last, cut := read.Words[len(read.Words)-1], ""
		if mayBeCut {
			cut = last
		}
		out.Family, out.FamilyToCheck = c.family(read, department, cut)
		if mayBeCut && !slices.Contains(out.ToCheck, last) {
			out.ToCheck = append(out.ToCheck, last)
		}
	}
	out.Similar = c.similar(out)
	return out
}

// known finds the product of a label that gives this name, else the product of this name.
func (c Catalog) known(name string) (catalogued, bool) {
	folded := Fold(name)
	for _, l := range c.labels {
		if l.folded == folded {
			if p, ok := withID(c.products, l.id); ok {
				return p, true
			}
		}
	}
	i := slices.IndexFunc(c.products, func(p catalogued) bool { return p.folded == folded })
	if i < 0 {
		return catalogued{}, false
	}
	return c.products[i], true
}

func withID(all []catalogued, id string) (catalogued, bool) {
	i := slices.IndexFunc(all, func(o catalogued) bool { return o.id == id })
	if i < 0 {
		return catalogued{}, false
	}
	return all[i], true
}

func (c Catalog) familyName(id string) string {
	f, _ := withID(c.families, id)
	return f.name
}

// family finds the family of a new product (ADR 0026): that of the same product in another quantity, else
// that of its need, else one whose name begins its own. Otherwise it is its own family, to check.
func (c Catalog) family(read LabelName, department, cut string) (name string, toCheck bool) {
	words := comparable(read.String())
	for _, p := range c.products {
		if slices.Equal(p.words, words) {
			return c.familyName(p.parent), false
		}
	}
	for _, l := range c.labels {
		if slices.Equal(l.words, words) {
			if p, ok := withID(c.products, l.id); ok {
				return c.familyName(p.parent), false
			}
		}
	}
	if need := c.needs.find(words, department, cut); need != "" {
		return c.familyOfNeed(need), false
	}
	best, most := "", 0
	for _, f := range c.families {
		if long := len(f.words); beginsAt(words, f.words) >= 0 && (long > most || long == most && f.name < best) {
			best, most = f.name, long
		}
	}
	if best != "" {
		return best, false
	}
	return c.named(LabelName{Words: read.Words}.String()), true
}

// familyOfNeed is the family that holds the most products of this need, whatever a person called it. When
// equal, the one with the name of the need goes first. Without any, it is the name of the need.
func (c Catalog) familyOfNeed(need string) string {
	best, count := c.named(need), map[string]int{}
	for _, p := range c.products {
		if c.needOf[p.id] == need {
			count[c.familyName(p.parent)]++
		}
	}
	for _, family := range slices.Sorted(maps.Keys(count)) {
		if count[family] > count[best] {
			best = family
		}
	}
	return best
}

// named gives the family already of this name, as it is written, else the name.
func (c Catalog) named(name string) string {
	i := slices.IndexFunc(c.families, func(f catalogued) bool { return f.folded == Fold(name) })
	if i < 0 {
		return name
	}
	return c.families[i].name
}

// FamilyName gives the first word of a product name, or two when the first is too vague. A
// linking word or a number does not count.
func FamilyName(product string) string {
	text, _, _ := takeQuantity(strings.ToUpper(product))
	var out []string
	needed := 1
	for _, word := range strings.Fields(strings.ToLower(text)) {
		if len(out) == 0 && !hasLetter(word) {
			continue
		}
		out = append(out, word)
		if linking[word] || !hasLetter(word) {
			continue
		}
		if len(out) == 1 && vague[word] {
			needed = 2
		}
		if needed--; needed == 0 {
			break
		}
	}
	for len(out) > 1 && linking[out[len(out)-1]] {
		out = out[:len(out)-1]
	}
	return strings.Join(out, " ")
}

func (c Catalog) similar(s Suggestion) []Followed {
	words := comparable(s.Product)
	type ranked struct {
		Followed
		inFamily bool
		common   int
	}
	var found []ranked
	for _, p := range c.products {
		if p.folded == Fold(s.Product) {
			continue
		}
		r := ranked{Followed: Followed{Product: p.name, Family: c.familyName(p.parent)}}
		r.inFamily = s.Family != "" && SameName(r.Family, s.Family)
		theirs := p.words
		if !r.inFamily && (len(theirs) == 0 || len(words) == 0 || theirs[0] != words[0]) {
			continue
		}
		for _, w := range theirs {
			if slices.Contains(words, w) {
				r.common++
			}
		}
		found = append(found, r)
	}
	slices.SortFunc(found, func(a, b ranked) int {
		if a.inFamily != b.inFamily {
			if a.inFamily {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(b.common, a.common), cmp.Compare(a.Product, b.Product))
	})
	var out []Followed
	for _, r := range found {
		out = append(out, r.Followed)
	}
	return out
}
