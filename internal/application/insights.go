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
	Trend  domain.Trend
	Bought []domain.Purchase
	// PriceLabel is the most bought label: prices of different products do not compare.
	PriceLabel string
	PerKilo    bool
	Prices     []PricePoint
	Labels     []string
}

// Insights analyses the purchases.
type Insights struct {
	receipts domain.Receipts
	items    domain.Items
	labels   domain.Labels
	signals  domain.Signals
	clock    domain.Clock
}

// NewInsights builds the use case.
func NewInsights(receipts domain.Receipts, items domain.Items, labels domain.Labels, signals domain.Signals,
	clock domain.Clock) *Insights {
	return &Insights{receipts: receipts, items: items, labels: labels, signals: signals, clock: clock}
}

// Overview sums up the receipts: averages over 90 days, spending over 6 months.
func (u *Insights) Overview(ctx context.Context) (Overview, error) {
	receipts, err := u.receipts.List(ctx)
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
	h, err := loadHistory(ctx, u.receipts, u.labels)
	if err != nil {
		return ItemInsight{}, err
	}
	signals, err := u.signals.List(ctx)
	if err != nil {
		return ItemInsight{}, err
	}
	loc := u.clock.Location()
	purchases := h.purchases(itemID, loc)
	insight := ItemInsight{
		Forecast: domain.NewForecast(item, purchases, dated(signals, itemID, u.clock), domain.DayOf(u.clock.Now(), loc)),
		Trend:    domain.TrendOf(purchases),
		Bought:   domain.MergeDays(purchases),
		Prices:   []PricePoint{},
		Labels:   []string{},
	}
	counts := map[string]int{}
	for _, l := range h.byItem[itemID] {
		if counts[l.Label] == 0 {
			insight.Labels = append(insight.Labels, l.Label)
		}
		counts[l.Label]++
		if counts[l.Label] > counts[insight.PriceLabel] {
			insight.PriceLabel = l.Label
		}
	}
	slices.Sort(insight.Labels)
	for _, l := range h.byItem[itemID] {
		if l.Label == insight.PriceLabel {
			insight.PerKilo = l.WeightGrams > 0
			insight.Prices = append(insight.Prices, PricePoint{On: domain.DayOf(l.At, loc), Cents: l.UnitPriceCents()})
		}
	}
	return insight, nil
}
