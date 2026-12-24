package domain

import (
	"cmp"
	"slices"
)

// ProductPurchase is a receipt line of a family.
type ProductPurchase struct {
	On        Day
	ProductID string
	// Department is the one printed on the receipt, "" when there is none.
	Department string
	// Content is what one package of the product holds.
	Content  Content
	Quantity int
	// WeightGrams is 0 for products sold by the piece.
	WeightGrams int
}

// UsualProduct is the most bought product, the latest bought when equal. It is "" without
// a purchase.
func UsualProduct(bought []ProductPurchase) string {
	ranked := RankProducts(bought)
	if len(ranked) == 0 {
		return ""
	}
	return ranked[0]
}

// RankProducts lists the products, the most bought first, then the latest bought.
func RankProducts(bought []ProductPurchase) []string {
	return rank(bought, func(p ProductPurchase) string { return p.ProductID })
}

// UsualDepartment is the department with the most purchases, the latest when equal, then the
// first by name. It is "" when no purchase has one.
func UsualDepartment(bought []ProductPurchase) string {
	for _, name := range rank(bought, func(p ProductPurchase) string { return p.Department }) {
		if name != "" {
			return name
		}
	}
	return ""
}

// rank lists the keys of the purchases, the most bought first, then the latest bought.
func rank(bought []ProductPurchase, key func(ProductPurchase) string) []string {
	count, last := map[string]int{}, map[string]Day{}
	var out []string
	for _, p := range bought {
		k := key(p)
		if count[k] == 0 {
			out = append(out, k)
			last[k] = p.On
		}
		count[k]++
		last[k] = max(last[k], p.On)
	}
	slices.SortFunc(out, func(a, b string) int {
		return cmp.Or(cmp.Compare(count[b], count[a]), cmp.Compare(last[b], last[a]), cmp.Compare(a, b))
	})
	return out
}

func (p ProductPurchase) units() float64 { return float64(max(1, p.Quantity)) }

func (p ProductPurchase) grams() float64 {
	if p.WeightGrams > 0 {
		return float64(p.WeightGrams)
	}
	return p.Content.Grams * p.units()
}

// InPacks counts the purchases of a family in packs of its usual product, so that sizes add
// up: 6 eggs are half a pack of 12. It counts by weight, volume or pieces, the first that
// every purchase knows. Without one, each package counts for one.
func InPacks(bought []ProductPurchase) []Purchase {
	usual := UsualProduct(bought)
	measure := ProductPurchase.units
	for _, m := range []func(ProductPurchase) float64{
		ProductPurchase.grams,
		func(p ProductPurchase) float64 { return p.Content.Millilitres * p.units() },
		func(p ProductPurchase) float64 { return float64(p.Content.Pieces) * p.units() },
	} {
		if !slices.ContainsFunc(bought, func(p ProductPurchase) bool { return m(p) <= 0 }) {
			measure = m
			break
		}
	}
	var packs []float64
	for _, p := range bought {
		if p.ProductID == usual {
			packs = append(packs, measure(p)/p.units())
		}
	}
	pack := median(packs)
	out := make([]Purchase, 0, len(bought))
	for _, p := range bought {
		out = append(out, Purchase{On: p.On, Quantity: measure(p) / pack})
	}
	return out
}
