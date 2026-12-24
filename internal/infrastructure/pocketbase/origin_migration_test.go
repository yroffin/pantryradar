package pocketbase

import (
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/domain"
)

// TestOldReceiptsComeFromMagasinsU goes back before the origin of receipts, then migrates.
func TestOldReceiptsComeFromMagasinsU(t *testing.T) {
	app := newApp(t)
	runner := core.NewMigrationsRunner(app, core.AppMigrations)
	reverted, err := runner.Down(2)
	must(t, err)
	if len(reverted) != 2 || reverted[1] != "1798400000_receipt_origin.go" {
		t.Fatalf("reverted %v", reverted)
	}
	receipts, imports := Receipts{App: app}, Imports{App: app}
	_, err = receipts.Save(ctx, domain.Reading{Receipt: domain.Receipt{Number: "1", PurchasedAt: time.Now()}})
	must(t, err)
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportDone, At: time.Now()}, domain.Sources{}))
	_, err = runner.Up()
	must(t, err)

	old, err := receipts.Get(ctx, "1")
	must(t, err)
	mail, err := imports.Find(ctx, "m")
	must(t, err)
	if old.Retailer != domain.RetailerU || old.Channel != domain.ChannelShopMail ||
		mail.Retailer != domain.RetailerU || mail.Channel != domain.ChannelShopMail {
		t.Errorf("got %+v, %+v", old, mail)
	}
	_, err = receipts.Save(ctx, domain.Reading{Receipt: domain.Receipt{Number: "2", PurchasedAt: time.Now(),
		Retailer: domain.RetailerCarrefour, Channel: domain.ChannelForwarded}})
	must(t, err)
	if r, err := receipts.Get(ctx, "2"); err != nil || r.Retailer != domain.RetailerCarrefour || r.Channel != domain.ChannelForwarded {
		t.Errorf("got %+v, %v", r, err)
	}
}
