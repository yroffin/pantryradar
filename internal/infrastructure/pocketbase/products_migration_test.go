package pocketbase

import (
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/domain"
)

// TestItemsBecomeFamilies goes back before the products, writes the old data, then migrates.
func TestItemsBecomeFamilies(t *testing.T) {
	app := newApp(t)
	runner := core.NewMigrationsRunner(app, core.AppMigrations)
	reverted, err := runner.Down(6)
	must(t, err)
	if len(reverted) != 6 || reverted[5] != "1798300000_products.go" {
		t.Fatalf("reverted %v", reverted)
	}
	save := func(collection string, values map[string]any) string {
		t.Helper()
		c, err := app.FindCollectionByNameOrId(collection)
		must(t, err)
		record := core.NewRecord(c)
		record.Load(values)
		must(t, app.Save(record))
		return record.Id
	}
	for n, label := range []string{"BEURRE DX PLAQ.250G", "BEURRE DX PLAQ.250G", "BEURRE DX PLAQ.250G (T)", "250G", "SAC"} {
		_, err := (Receipts{App: app}).Save(ctx, domain.Reading{Receipt: domain.Receipt{Number: string(rune('a' + n)),
			PurchasedAt: time.Now(), Lines: []domain.Line{{Department: "LAITS", Label: label, Quantity: 1}}}})
		must(t, err)
	}
	item := func(name string) string {
		return save("item", map[string]any{"name": name, "kind": "always", "manual_days": 9})
	}
	butter, other, upper, lower := item("Beurre"), item("Autre"), item("Écrevisses"), item("écrevisses")
	save("label", map[string]any{"text": "BEURRE DX PLAQ.250G (T)", "item": other})
	save("label", map[string]any{"text": "BEURRE DX PLAQ.250G", "item": butter})
	save("label", map[string]any{"text": "250G", "item": other})
	save("label", map[string]any{"text": "SAC"})
	save("stock_signal", map[string]any{"item": butter, "kind": "still_have", "at": time.Now()})
	save("list_entry", map[string]any{"item": butter, "added_at": time.Now()})

	_, err = runner.Up()
	must(t, err)
	names := map[string]string{}
	items, err := Items{App: app}.List(ctx)
	must(t, err)
	for _, i := range items {
		names[i.ID] = i.Name
		if i.Kind != domain.KindAlways || i.ManualDays != 9 {
			t.Errorf("settings lost: %+v", i)
		}
	}
	if len(items) != 4 || names[butter] != "beurre" || names[other] != "autre" || names[upper] != "Écrevisses" || names[lower] != "écrevisses" {
		t.Errorf("got %v", names)
	}
	products, err := Products{App: app}.List(ctx)
	must(t, err)
	byID := map[string]domain.Product{}
	for _, p := range products {
		byID[p.ID] = p
	}
	links, err := Labels{App: app}.List(ctx)
	must(t, err)
	shared := byID[links["BEURRE DX PLAQ.250G"]]
	if len(products) != 2 || shared.Name != "beurre doux 250g" || shared.ItemID != butter || links["BEURRE DX PLAQ.250G (T)"] != shared.ID {
		t.Errorf("got %+v, %v", products, links)
	}
	if ignored, known := links["SAC"]; !known || ignored != "" || byID[links["250G"]].Name != "250g" {
		t.Errorf("got %v", links)
	}
	signals, err := Signals{App: app}.List(ctx)
	must(t, err)
	entries, err := ShoppingList{App: app}.List(ctx)
	must(t, err)
	if len(signals) != 1 || signals[0].ItemID != butter || len(entries) != 1 || entries[0].ItemID != butter {
		t.Errorf("got %v, %v", signals, entries)
	}
}
