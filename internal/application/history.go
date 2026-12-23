package application

import (
	"context"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// boughtLine is a receipt line with the time of its receipt.
type boughtLine struct {
	domain.Line
	At time.Time
}

// history joins receipts, labels and items: what was bought of each item.
type history struct {
	receipts []domain.Receipt
	labels   map[string]string
	byItem   map[string][]boughtLine
}

func loadHistory(ctx context.Context, receipts domain.Receipts, labels domain.Labels) (*history, error) {
	all, err := receipts.List(ctx)
	if err != nil {
		return nil, err
	}
	links, err := labels.List(ctx)
	if err != nil {
		return nil, err
	}
	h := &history{receipts: all, labels: links, byItem: map[string][]boughtLine{}}
	for _, r := range all {
		for _, l := range r.Lines {
			if id := links[l.Label]; id != "" {
				h.byItem[id] = append(h.byItem[id], boughtLine{Line: l, At: r.PurchasedAt})
			}
		}
	}
	return h, nil
}

func (h *history) purchases(itemID string, loc *time.Location) []domain.Purchase {
	var out []domain.Purchase
	for _, l := range h.byItem[itemID] {
		out = append(out, domain.Purchase{On: domain.DayOf(l.At, loc), Quantity: l.Quantity})
	}
	return out
}
