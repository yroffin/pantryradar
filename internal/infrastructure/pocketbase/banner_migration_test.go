package pocketbase

import (
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/domain"
)

// TestOldCarrefourReceiptsComeFromContact goes back before the banners, then migrates.
func TestOldCarrefourReceiptsComeFromContact(t *testing.T) {
	app := newApp(t)
	runner := core.NewMigrationsRunner(app, core.AppMigrations)
	reverted, err := runner.Down(3)
	must(t, err)
	if len(reverted) != 3 || reverted[2] != "1798500000_receipt_banner.go" {
		t.Fatalf("reverted %v", reverted)
	}
	receipts := Receipts{App: app}
	save := func(number string, retailer domain.Retailer, banner domain.Banner) {
		t.Helper()
		_, err := receipts.Save(ctx, domain.Reading{Receipt: domain.Receipt{Number: number, PurchasedAt: time.Now(), Retailer: retailer, Banner: banner}})
		must(t, err)
	}
	save("c", domain.RetailerCarrefour, "")
	save("u", domain.RetailerU, "")
	_, err = runner.Up()
	must(t, err)
	save("m", domain.RetailerCarrefour, domain.BannerMarket)
	for number, want := range map[string]domain.Banner{"c": domain.BannerContact, "u": "", "m": domain.BannerMarket} {
		if r, err := receipts.Get(ctx, number); err != nil || r.Banner != want {
			t.Errorf("%s: got %q, %v", number, r.Banner, err)
		}
	}
}
