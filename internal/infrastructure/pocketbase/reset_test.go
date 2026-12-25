package pocketbase

import (
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

func TestClearingTheArrangementKeepsTheReceipts(t *testing.T) {
	app := newApp(t)
	receipts := Receipts{App: app}
	_, err := receipts.Save(ctx, domain.Reading{Receipt: domain.Receipt{Number: "r-1", PurchasedAt: time.Now(), TotalCents: 100,
		Lines: []domain.Line{{Label: "BEURRE", AmountCents: 100, Quantity: 1}}}})
	must(t, err)
	must(t, Imports{App: app}.Record(ctx, domain.MailImport{MessageID: "m-1", Status: domain.ImportDone, At: time.Now()}, domain.Sources{}))
	butter, err := Items{App: app}.Save(ctx, domain.Item{Name: "beurre", Kind: domain.KindCyclic})
	must(t, err)
	soft, err := Products{App: app}.Save(ctx, domain.Product{Name: "beurre 250g", ItemID: butter.ID})
	must(t, err)
	labels := Labels{App: app}
	must(t, labels.Assign(ctx, "BEURRE", soft.ID))
	must(t, labels.Assign(ctx, "SAC", ""))
	must(t, Aisles{App: app}.Change(ctx, domain.AisleChange{Save: []domain.Aisle{{Name: "frais"}}, ItemIDs: []string{butter.ID}}))
	must(t, Signals{App: app}.Add(ctx, domain.Signal{ItemID: butter.ID, Kind: domain.SignalStillHave, At: time.Now()}))
	must(t, ShoppingList{App: app}.Put(ctx, domain.ListEntry{ItemID: butter.ID, ProductID: soft.ID, AddedAt: time.Now()}))

	must(t, Arrangement{App: app}.Clear(ctx))
	must(t, Arrangement{App: app}.Clear(ctx)) // nothing left: no failure
	for collection, want := range map[string]int{
		"label": 0, "product": 0, "item": 0, "aisle": 0, "stock_signal": 0, "list_entry": 0,
		"receipt": 1, "receipt_line": 1, "mail_import": 1,
	} {
		records, err := all(app, collection, "")
		must(t, err)
		if len(records) != want {
			t.Errorf("%s: got %d records, want %d", collection, len(records), want)
		}
	}
}
