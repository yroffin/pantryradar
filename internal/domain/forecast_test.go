package domain

import (
	"testing"
	"time"
)

func every(start, gap, times, quantity int) []Purchase {
	var out []Purchase
	for i := range times {
		out = append(out, Purchase{On: Day(start + i*gap), Quantity: float64(quantity)})
	}
	return out
}

func TestUnitDaysNeedsThreeShoppingDays(t *testing.T) {
	if _, ok := UnitDays(every(0, 18, 2, 1)); ok {
		t.Error("two purchases must not make a rhythm")
	}
	sameDay := append(every(0, 18, 2, 1), Purchase{On: 18, Quantity: 1})
	if _, ok := UnitDays(sameDay); ok {
		t.Error("two purchases of the same day count once")
	}
	if days, ok := UnitDays(every(0, 18, 3, 1)); !ok || days != 18 {
		t.Errorf("got %v %v, want 18", days, ok)
	}
}

func TestUnitDaysTakesQuantityIntoAccount(t *testing.T) {
	if days, _ := UnitDays(every(0, 40, 4, 2)); days != 20 {
		t.Errorf("two units bought every 40 days last 20 days each, got %v", days)
	}
}

func TestUnitDaysIgnoresOneHoliday(t *testing.T) {
	purchases := []Purchase{{0, 1}, {18, 1}, {36, 1}, {90, 1}, {108, 1}, {126, 1}}
	if days, _ := UnitDays(purchases); days != 18 {
		t.Errorf("one long gap must not bend the rhythm, got %v", days)
	}
}

func TestForecast(t *testing.T) {
	butter := Item{ID: "b", Name: "Beurre", Kind: KindCyclic}
	regular := every(0, 20, 4, 1) // last on day 60, runs out on day 80
	tests := []struct {
		name      string
		item      Item
		purchases []Purchase
		signals   []DatedSignal
		today     Day
		status    Status
		daysLeft  int
		review    bool
	}{
		{"just bought", butter, regular, nil, 61, StatusOK, 19, false},
		{"seven days left is not low yet", butter, regular, nil, 73, StatusOK, 7, false},
		{"six days left", butter, regular, nil, 74, StatusLow, 6, true},
		{"overdue", butter, regular, nil, 85, StatusLow, -5, true},
		{"left the habits", butter, regular, nil, 121, StatusForgotten, -41, false},
		{"too few purchases", butter, every(0, 20, 2, 1), nil, 40, StatusUnknown, 0, false},
		{"manual duration", Item{Kind: KindCyclic, ManualDays: 10}, every(0, 20, 1, 1), nil, 5, StatusLow, 5, true},
		{"never bought", butter, nil, nil, 5, StatusUnknown, 0, false},
		{"still have some", butter, regular, []DatedSignal{{SignalStillHave, 78}}, 79, StatusLow, 4, false},
		{"still have some, later", butter, regular, []DatedSignal{{SignalStillHave, 78}}, 83, StatusLow, 0, true},
		{"ran out early", butter, regular, []DatedSignal{{SignalRanOut, 65}}, 66, StatusLow, -1, true},
		{"ran out, never bought", butter, nil, []DatedSignal{{SignalRanOut, 5}}, 5, StatusLow, 0, true},
		{"signal older than the purchase", butter, regular, []DatedSignal{{SignalRanOut, 50}}, 61, StatusOK, 19, false},
		{"ran out then bought the same day", butter, regular, []DatedSignal{{SignalRanOut, 60}}, 61, StatusOK, 19, false},
		{"bought elsewhere", butter, regular, []DatedSignal{{SignalBoughtElsewhere, 80}}, 81, StatusOK, 19, false},
		{"always proposed", Item{Kind: KindAlways}, regular, nil, 61, StatusLow, 19, true},
		{"always, still have some", Item{Kind: KindAlways}, regular, []DatedSignal{{SignalStillHave, 61}}, 62, StatusLow, 18, false},
		{"occasional", Item{Kind: KindOccasional}, regular, nil, 79, StatusOK, 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewForecast(tt.item, tt.purchases, tt.signals, tt.today)
			if f.Status != tt.status || f.DaysLeft != tt.daysLeft || f.ToReview(tt.today) != tt.review {
				t.Errorf("got %s, %d days, review %v; want %s, %d, %v",
					f.Status, f.DaysLeft, f.ToReview(tt.today), tt.status, tt.daysLeft, tt.review)
			}
			if f.Level < 0 || f.Level > 1 {
				t.Errorf("level %v out of range", f.Level)
			}
		})
	}
}

func TestTrend(t *testing.T) {
	slow := []Purchase{{0, 1}, {20, 1}, {40, 1}, {60, 1}, {70, 1}, {80, 1}, {90, 1}}
	if got := TrendOf(slow); got != TrendFaster {
		t.Errorf("got %q, want faster", got)
	}
	if got := TrendOf(every(0, 20, 7, 1)); got != TrendNone {
		t.Errorf("a steady rhythm has no trend, got %q", got)
	}
	if got := TrendOf(slow[:5]); got != TrendNone {
		t.Errorf("too few purchases for a trend, got %q", got)
	}
}

func TestDayOfUsesTheLocalCalendar(t *testing.T) {
	paris := time.FixedZone("CET", 3600)
	late := time.Date(2026, 12, 18, 23, 30, 0, 0, time.UTC)
	if got := DayOf(late, paris).String(); got != "2026-12-19" {
		t.Errorf("got %s", got)
	}
}

func TestUnitPrice(t *testing.T) {
	if got := (Line{AmountCents: 448, Quantity: 2}).UnitPriceCents(); got != 224 {
		t.Errorf("per piece: %d", got)
	}
	if got := (Line{AmountCents: 2537, Quantity: 1, WeightGrams: 840}).UnitPriceCents(); got != 3020 {
		t.Errorf("per kilogram: %d", got)
	}
}
