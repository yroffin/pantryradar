package application

import (
	"cmp"
	"context"
	"math"
	"slices"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// overviewDays is the period of the averages, overviewMonths the one of the chart.
const (
	overviewDays   = 90
	overviewMonths = 6
	maxDepartments = 5
)

// MonthSpend is what was spent in a month (YYYY-MM).
type MonthSpend struct {
	Month       string
	AmountCents int
}

// DepartmentSpend is what was spent in a department of the shop.
type DepartmentSpend struct {
	Department  string
	AmountCents int
}

// Overview sums up the shopping of the household.
type Overview struct {
	Receipts           int
	Since              *domain.Day
	AverageBasketCents int
	TripsPerMonth      float64
	Months             []MonthSpend
	Departments        []DepartmentSpend
}

// PricePoint is the price of one unit, or of one kilogram, on a day.
type PricePoint struct {
	On    domain.Day
	Cents int
}

// ItemInsight tells the story of an item.
type ItemInsight struct {
	domain.Forecast
	Trend domain.Trend
	// Products are those bought, the usual one first.
	Products []ProductInsight
	// Listed is the ID of the product the list asks for, "" when there is none.
	Listed string
}

// ProductInsight is what was bought of a product and at which price, with the labels it comes
// from. Prices of different products do not compare.
type ProductInsight struct {
	domain.Product
	Labels []string
	// Sources tells where each label comes from, by label then retailer.
	Sources []LabelSource
	// Bought has one entry per day, in packs of this product.
	Bought  []domain.Purchase
	PerKilo bool
	Prices  []PricePoint
}

// LabelSource is what the receipts of a retailer hold of a label.
type LabelSource struct {
	Label    string
	Retailer domain.Retailer
	Count    int
	// LastReceipt is the number of the latest receipt, LastAt its date.
	LastReceipt string
	LastAt      time.Time
}

// Insights analyses the purchases.
type Insights struct {
	purchases Purchases
	items     domain.Items
	signals   domain.Signals
	list      domain.ShoppingList
	clock     domain.Clock
}

// NewInsights builds the use case.
func NewInsights(purchases Purchases, items domain.Items, signals domain.Signals, list domain.ShoppingList,
	clock domain.Clock) *Insights {
	return &Insights{purchases: purchases, items: items, signals: signals, list: list, clock: clock}
}

// Overview sums up the receipts: averages over 90 days, spending over 6 months.
func (u *Insights) Overview(ctx context.Context) (Overview, error) {
	receipts, err := u.purchases.Receipts.List(ctx)
	if err != nil {
		return Overview{}, err
	}
	loc, now := u.clock.Location(), u.clock.Now()
	today := domain.DayOf(now, loc)
	o := Overview{Receipts: len(receipts), Months: []MonthSpend{}, Departments: []DepartmentSpend{}}
	if len(receipts) == 0 {
		return o, nil
	}
	first := domain.DayOf(receipts[0].PurchasedAt, loc)
	o.Since = &first

	y, m, _ := now.In(loc).Date()
	index := map[string]int{}
	for i := overviewMonths - 1; i >= 0; i-- {
		month := time.Date(y, m-time.Month(i), 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
		index[month] = len(o.Months)
		o.Months = append(o.Months, MonthSpend{Month: month})
	}
	total, count, trips := 0, 0, map[domain.Day]bool{}
	departments := map[string]int{}
	for _, r := range receipts {
		if i, ok := index[r.PurchasedAt.In(loc).Format("2006-01")]; ok {
			o.Months[i].AmountCents += r.TotalCents
		}
		day := domain.DayOf(r.PurchasedAt, loc)
		if today-day >= overviewDays {
			continue
		}
		total += r.TotalCents
		count++
		trips[day] = true
		for _, l := range r.Lines {
			departments[l.Department] += l.AmountCents
		}
	}
	if count > 0 {
		o.AverageBasketCents = (total + count/2) / count
		// A history shorter than the period must not lower the frequency.
		days := min(overviewDays, max(30, int(today-first)+1))
		o.TripsPerMonth = math.Round(float64(len(trips))*300/float64(days)) / 10
	}
	for name, amount := range departments {
		o.Departments = append(o.Departments, DepartmentSpend{Department: name, AmountCents: amount})
	}
	slices.SortFunc(o.Departments, func(a, b DepartmentSpend) int {
		return cmp.Or(cmp.Compare(b.AmountCents, a.AmountCents), cmp.Compare(a.Department, b.Department))
	})
	o.Departments = o.Departments[:min(len(o.Departments), maxDepartments)]
	return o, nil
}

// Item tells the story of one item.
func (u *Insights) Item(ctx context.Context, itemID string) (ItemInsight, error) {
	item, err := findItem(ctx, u.items, itemID)
	if err != nil {
		return ItemInsight{}, err
	}
	h, err := u.purchases.load(ctx)
	if err != nil {
		return ItemInsight{}, err
	}
	signals, err := u.signals.List(ctx)
	if err != nil {
		return ItemInsight{}, err
	}
	entries, err := u.list.List(ctx)
	if err != nil {
		return ItemInsight{}, err
	}
	loc := u.clock.Location()
	purchases := h.purchases(itemID, loc)
	insight := ItemInsight{
		Forecast: domain.NewForecast(item, purchases, dated(signals, itemID, u.clock), domain.DayOf(u.clock.Now(), loc)),
		Trend:    domain.TrendOf(purchases),
		Products: []ProductInsight{},
	}
	lines := h.lines(itemID, loc)
	for _, id := range domain.RankProducts(lines) {
		product := productInsight(id, h.byItem[itemID], loc)
		others := func(p domain.ProductPurchase) bool { return p.ProductID != id }
		product.Bought = domain.MergeDays(domain.InPacks(slices.DeleteFunc(slices.Clone(lines), others)))
		insight.Products = append(insight.Products, product)
	}
	if i := slices.IndexFunc(entries, func(e domain.ListEntry) bool { return e.ItemID == itemID }); i >= 0 {
		if h.productOf(itemID, entries[i].ProductID) != "" {
			insight.Listed = entries[i].ProductID
		}
	}
	return insight, nil
}

func productInsight(id string, lines []boughtLine, loc *time.Location) ProductInsight {
	out := ProductInsight{Labels: []string{}, Sources: []LabelSource{}, Prices: []PricePoint{}}
	for _, l := range lines {
		if l.Product.ID != id {
			continue
		}
		out.Product = l.Product
		if !slices.Contains(out.Labels, l.Label) {
			out.Labels = append(out.Labels, l.Label)
		}
		i := slices.IndexFunc(out.Sources, func(s LabelSource) bool { return s.Label == l.Label && s.Retailer == l.Retailer })
		if i < 0 {
			i = len(out.Sources)
			out.Sources = append(out.Sources, LabelSource{Label: l.Label, Retailer: l.Retailer})
		}
		// The lines come oldest first.
		source := &out.Sources[i]
		source.Count++
		source.LastReceipt, source.LastAt = l.Receipt, l.At
		// A price per piece and a price per kilogram do not compare: the latest kind wins.
		if weighed := l.WeightGrams > 0; weighed != out.PerKilo {
			out.PerKilo, out.Prices = weighed, []PricePoint{}
		}
		out.Prices = append(out.Prices, PricePoint{On: domain.DayOf(l.At, loc), Cents: l.UnitPriceCents()})
	}
	slices.Sort(out.Labels)
	slices.SortFunc(out.Sources, func(a, b LabelSource) int {
		return cmp.Or(cmp.Compare(a.Label, b.Label), cmp.Compare(a.Retailer, b.Retailer))
	})
	return out
}
