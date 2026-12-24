package domain

import (
	"math"
	"slices"
)

const (
	// MinPurchases is the number of shopping days needed before a rhythm is trusted.
	MinPurchases = 3
	// LowDays is the number of days left under which an item is running low.
	LowDays = 7
	// minSnoozeDays is the shortest time "I still have some" silences an item.
	minSnoozeDays = 3
	// forgottenFactor: an item not bought for this many times its expected duration
	// has left the habits of the household.
	forgottenFactor = 3
	// trendGaps is the number of recent intervals compared with the older ones.
	trendGaps = 3
	// trendRatio is the smallest change of rhythm worth telling.
	trendRatio = 0.25
)

// Purchase is a quantity bought on a day, in packs of the usual product (see InPacks).
type Purchase struct {
	On       Day
	Quantity float64
}

// Status sums up the stock of an item.
type Status string

// The statuses of a forecast.
const (
	StatusLow       Status = "low"
	StatusOK        Status = "ok"
	StatusUnknown   Status = "unknown"
	StatusForgotten Status = "forgotten"
)

// Trend tells how a rhythm changes.
type Trend string

// The trends of a rhythm.
const (
	TrendNone   Trend = ""
	TrendFaster Trend = "faster"
	TrendSlower Trend = "slower"
)

// Forecast is the estimated stock of an item. It is computed, never stored.
type Forecast struct {
	Item   Item
	Status Status
	// UnitDays is how long one unit lasts, 0 when unknown.
	UnitDays float64
	// DaysLeft may be negative; it means nothing when the status is unknown.
	DaysLeft int
	// Level is the estimated share left of the last purchase, from 0 to 1.
	Level        float64
	LastPurchase *Day
	Purchases    int
	// SnoozedUntil is the day the item may be proposed again after "I still have some".
	SnoozedUntil *Day
}

// ToReview tells whether the item must be proposed before an order.
func (f Forecast) ToReview(today Day) bool {
	return f.Status == StatusLow && (f.SnoozedUntil == nil || today >= *f.SnoozedUntil)
}

// MergeDays sorts purchases and adds up those of the same day.
func MergeDays(purchases []Purchase) []Purchase {
	sorted := slices.Clone(purchases)
	slices.SortStableFunc(sorted, func(a, b Purchase) int { return int(a.On - b.On) })
	var merged []Purchase
	for _, p := range sorted {
		if p.Quantity <= 0 {
			p.Quantity = 1
		}
		if n := len(merged); n > 0 && merged[n-1].On == p.On {
			merged[n-1].Quantity += p.Quantity
			continue
		}
		merged = append(merged, p)
	}
	return merged
}

// UnitDays returns how long one unit lasts: the median of the intervals between
// purchases, each divided by the quantity bought at its start. It is false under
// MinPurchases shopping days.
func UnitDays(purchases []Purchase) (float64, bool) {
	merged := MergeDays(purchases)
	if len(merged) < MinPurchases {
		return 0, false
	}
	return median(gaps(merged)), true
}

// TrendOf compares the last intervals with the older ones.
func TrendOf(purchases []Purchase) Trend {
	all := gaps(MergeDays(purchases))
	if len(all) < 2*trendGaps {
		return TrendNone
	}
	older, recent := median(all[:len(all)-trendGaps]), median(all[len(all)-trendGaps:])
	switch {
	case recent <= older*(1-trendRatio):
		return TrendFaster
	case recent >= older*(1+trendRatio):
		return TrendSlower
	}
	return TrendNone
}

// DatedSignal is a signal placed on a calendar day.
type DatedSignal struct {
	Kind SignalKind
	On   Day
}

// NewForecast estimates the stock of an item from its purchases and from what people
// said about it.
func NewForecast(item Item, purchases []Purchase, signals []DatedSignal, today Day) Forecast {
	all := slices.Clone(purchases)
	for _, s := range signals {
		if s.Kind == SignalBoughtElsewhere {
			all = append(all, Purchase{On: s.On, Quantity: 1})
		}
	}
	all = MergeDays(all)
	f := Forecast{Item: item, Status: StatusUnknown, Purchases: len(all)}

	unit, known := UnitDays(all)
	if !known && item.ManualDays > 0 {
		unit, known = float64(item.ManualDays), true
	}
	if known {
		f.UnitDays = unit
	}

	// Without a purchase, any signal counts.
	last := Day(math.MinInt32)
	full := 0.0
	if len(all) > 0 {
		p := all[len(all)-1]
		last = p.On
		f.LastPurchase = &p.On
		full = unit * p.Quantity
	}
	runOut, estimated := last, false
	if known && f.LastPurchase != nil {
		runOut, estimated = last+Day(math.Round(full)), true
	}

	ranOut, heard := false, false
	ordered := slices.Clone(signals)
	slices.SortStableFunc(ordered, func(a, b DatedSignal) int { return int(a.On - b.On) })
	for _, s := range ordered {
		if s.On < last {
			continue
		}
		switch s.Kind {
		case SignalStillHave:
			until := s.On + Day(max(minSnoozeDays, int(math.Round(unit/4))))
			f.SnoozedUntil = &until
			runOut = max(runOut, until)
			ranOut, heard = false, true
		case SignalRanOut:
			// Bought and finished the same day is not a thing: the purchase came after.
			if s.On == last {
				continue
			}
			runOut, estimated = s.On, true
			f.SnoozedUntil = nil
			ranOut, heard = true, true
		}
	}

	if estimated {
		f.DaysLeft = int(runOut - today)
		if full > 0 {
			f.Level = min(1, max(0, float64(f.DaysLeft)/full))
		}
	}
	switch {
	case ranOut:
		f.Status = StatusLow
	case item.Kind == KindAlways:
		f.Status = StatusLow
	case !estimated:
		f.Status = StatusUnknown
	case !heard && float64(today-last) > forgottenFactor*full:
		f.Status = StatusForgotten
	case item.Kind == KindOccasional:
		f.Status = StatusOK
	case f.DaysLeft < LowDays:
		f.Status = StatusLow
	default:
		f.Status = StatusOK
	}
	return f
}

func gaps(merged []Purchase) []float64 {
	var out []float64
	for i := 1; i < len(merged); i++ {
		out = append(out, float64(merged[i].On-merged[i-1].On)/merged[i-1].Quantity)
	}
	return out
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	s := slices.Sorted(slices.Values(values))
	if n := len(s); n%2 == 0 {
		return (s[n/2-1] + s[n/2]) / 2
	}
	return s[len(s)/2]
}
