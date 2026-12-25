package application

import (
	"context"
	"slices"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// Purchases gives what was bought of each family: receipts, joined to labels and products.
type Purchases struct {
	Receipts domain.Receipts
	Labels   domain.Labels
	Products domain.Products
}

// boughtLine is a receipt line with its product and what is needed of its receipt.
type boughtLine struct {
	domain.Line
	Product domain.Product
	At      time.Time
	// Receipt is the number of the receipt.
	Receipt  string
	Retailer domain.Retailer
}

// history joins receipts, labels, products and items: what was bought of each item.
type history struct {
	receipts []domain.Receipt
	// labels gives the product ID of each sorted label, "" for an ignored one.
	labels   map[string]string
	products []domain.Product
	byItem   map[string][]boughtLine
}

func (p Purchases) load(ctx context.Context) (*history, error) {
	all, err := p.Receipts.List(ctx)
	if err != nil {
		return nil, err
	}
	links, err := p.Labels.List(ctx)
	if err != nil {
		return nil, err
	}
	products, err := p.Products.List(ctx)
	if err != nil {
		return nil, err
	}
	h := &history{receipts: all, labels: links, products: products, byItem: map[string][]boughtLine{}}
	byID := make(map[string]domain.Product, len(products))
	for _, product := range products {
		byID[product.ID] = product
	}
	for _, r := range all {
		for _, l := range r.Lines {
			if product, sorted := byID[links[l.Label]]; sorted {
				h.byItem[product.ItemID] = append(h.byItem[product.ItemID], boughtLine{
					Line: l, Product: product, At: r.PurchasedAt, Receipt: r.Number, Retailer: r.Retailer})
			}
		}
	}
	return h, nil
}

func (h *history) lines(itemID string, loc *time.Location) []domain.ProductPurchase {
	var out []domain.ProductPurchase
	for _, l := range h.byItem[itemID] {
		out = append(out, domain.ProductPurchase{On: domain.DayOf(l.At, loc), ProductID: l.Product.ID, Department: l.Department,
			Content: domain.ContentOf(l.Product.Name), Quantity: l.Quantity, WeightGrams: l.WeightGrams})
	}
	return out
}

func (h *history) purchases(itemID string, loc *time.Location) []domain.Purchase {
	return domain.InPacks(h.lines(itemID, loc))
}

// productOf is the name of a product of this family, "" when it is not there.
func (h *history) productOf(itemID, productID string) string {
	i := slices.IndexFunc(h.products, func(p domain.Product) bool { return p.ID == productID && p.ItemID == itemID })
	if i < 0 {
		return ""
	}
	return h.products[i].Name
}

// productName is "" when there is no such product.
func (h *history) productName(id string) string {
	i := slices.IndexFunc(h.products, func(p domain.Product) bool { return p.ID == id })
	if i < 0 {
		return ""
	}
	return h.products[i].Name
}
