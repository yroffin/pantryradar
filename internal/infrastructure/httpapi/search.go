package httpapi

import (
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/domain"
)

type foundPurchaseJSON struct {
	lineJSON
	Number      string          `json:"number"`
	Retailer    domain.Retailer `json:"retailer"`
	Banner      domain.Banner   `json:"banner"`
	PurchasedAt string          `json:"purchasedAt"`
	Invalidated bool            `json:"invalidated"`
}

type foundLabelJSON struct {
	Label     string              `json:"label"`
	Product   string              `json:"product"`
	Count     int                 `json:"count"`
	Cents     int                 `json:"cents"`
	Purchases []foundPurchaseJSON `json:"purchases"`
}

type foundPlaceJSON struct {
	Place  string           `json:"place"`
	ItemID string           `json:"itemId"`
	Item   string           `json:"item"`
	Count  int              `json:"count"`
	Cents  int              `json:"cents"`
	Labels []foundLabelJSON `json:"labels"`
}

func (a API) searchReceipts(e *core.RequestEvent) error {
	places, err := a.Search.Find(e.Request.Context(), e.Request.URL.Query().Get("q"))
	out := make([]foundPlaceJSON, 0, len(places))
	for _, p := range places {
		place := foundPlaceJSON{Place: string(p.Place), ItemID: p.Item.ID, Item: p.Item.Name, Count: p.Count, Cents: p.AmountCents}
		for _, l := range p.Labels {
			label := foundLabelJSON{Label: l.Label, Product: l.Product, Count: l.Count, Cents: l.AmountCents}
			for _, b := range l.Purchases {
				label.Purchases = append(label.Purchases, foundPurchaseJSON{lineJSON: toLine(b.Line), Number: b.ReceiptNumber, Retailer: b.Retailer, Banner: b.Banner,
					PurchasedAt: b.At.Format(time.RFC3339), Invalidated: b.Invalidated})
			}
			place.Labels = append(place.Labels, label)
		}
		out = append(out, place)
	}
	return answer(e, out, err)
}
