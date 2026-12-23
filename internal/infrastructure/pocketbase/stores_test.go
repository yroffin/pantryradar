package pocketbase

import (
	"context"
	"errors"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/placard/internal/domain"
	_ "github.com/yroffin/placard/migrations"
)

var ctx = context.Background()

func newApp(t *testing.T) core.App {
	t.Helper()
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	return app
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestReceiptsAreSavedOnce(t *testing.T) {
	store := Receipts{App: newApp(t)}
	r := domain.Receipt{Number: "1", PurchasedAt: time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC), Store: "s", TotalCents: 713,
		Lines: []domain.Line{{Department: "D", Label: "A", AmountCents: 448, Quantity: 2},
			{Department: "D", Label: "B", AmountCents: 265, Quantity: 1, WeightGrams: 840}}}
	created, err := store.Save(ctx, r, []byte("%PDF-1.4"))
	must(t, err)
	again, err := store.Save(ctx, r, nil)
	must(t, err)
	if !created || again {
		t.Errorf("created %v then %v", created, again)
	}
	all, err := store.List(ctx)
	must(t, err)
	if len(all) != 1 || len(all[0].Lines) != 2 || all[0].Lines[1] != r.Lines[1] || !all[0].PurchasedAt.Equal(r.PurchasedAt) {
		t.Errorf("got %+v", all)
	}
}

func TestAReceiptIsAllOrNothing(t *testing.T) {
	store := Receipts{App: newApp(t)}
	r := domain.Receipt{Number: "1", PurchasedAt: time.Now(), Lines: []domain.Line{{Label: "A"}, {Label: ""}}}
	if _, err := store.Save(ctx, r, nil); err == nil {
		t.Fatal("a line without label must be refused")
	}
	all, err := store.List(ctx)
	must(t, err)
	if len(all) != 0 {
		t.Errorf("a half receipt was kept: %+v", all)
	}
}

func TestItemsLabelsListAndSignals(t *testing.T) {
	app := newApp(t)
	items := Items{App: app}
	butter, err := items.Save(ctx, domain.Item{Name: "Beurre", Kind: domain.KindCyclic})
	must(t, err)
	if _, err := items.Save(ctx, domain.Item{Name: "beurre", Kind: domain.KindCyclic}); err == nil {
		t.Error("two items cannot share a name")
	}
	butter.Name = "Beurre doux"
	_, err = items.Save(ctx, butter)
	must(t, err)

	labels := Labels{App: app}
	must(t, labels.Assign(ctx, "BEURRE", butter.ID))
	must(t, labels.Assign(ctx, "SAC", ""))
	links, err := labels.List(ctx)
	must(t, err)
	if links["BEURRE"] != butter.ID || len(links) != 2 {
		t.Errorf("got %v", links)
	}

	list := ShoppingList{App: app}
	must(t, list.Put(ctx, domain.ListEntry{ItemID: butter.ID, AddedAt: time.Now()}))
	must(t, list.Put(ctx, domain.ListEntry{ItemID: butter.ID, AddedAt: time.Now(), Done: true}))
	entries, err := list.List(ctx)
	must(t, err)
	if len(entries) != 1 || !entries[0].Done {
		t.Errorf("got %+v", entries)
	}
	must(t, list.Remove(ctx, butter.ID))
	must(t, list.Remove(ctx, butter.ID))

	signals := Signals{App: app}
	must(t, signals.Add(ctx, domain.Signal{ItemID: butter.ID, Kind: domain.SignalRanOut, At: time.Now()}))
	heard, err := signals.List(ctx)
	must(t, err)
	if len(heard) != 1 || heard[0].Kind != domain.SignalRanOut {
		t.Errorf("got %+v", heard)
	}

	imports := Imports{App: app}
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportFailed, Error: "x", At: time.Now()}))
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportDone, At: time.Now()}))
	traces, err := imports.List(ctx)
	must(t, err)
	if len(traces) != 1 || traces[0].Status != domain.ImportDone || traces[0].Error != "" {
		t.Errorf("got %+v", traces)
	}
}

func TestScans(t *testing.T) {
	scans := Scans{App: newApp(t)}
	start := time.Date(2026, 12, 23, 22, 15, 0, 0, time.UTC)
	run := domain.NewScanRun(domain.ScanFromSchedule, start)
	run.Steps[domain.StepOpen] = domain.StepProgress{State: domain.StepDone, Duration: 1500 * time.Millisecond}
	first, err := scans.Save(ctx, run)
	must(t, err)
	first.Counts = domain.ScanCounts{Found: 7, New: 6, Read: 5, Unreadable: 1, Imported: 3, Known: 2, Removed: 4}
	first.Fail(domain.StepSettle, "x")
	first.Finish(start.Add(time.Minute))
	_, err = scans.Save(ctx, first)
	must(t, err)
	got, err := scans.Get(ctx, first.ID)
	must(t, err)
	if !got.StartedAt.Equal(first.StartedAt) || !got.EndedAt.Equal(first.EndedAt) {
		t.Errorf("dates: %+v", got)
	}
	got.StartedAt, got.EndedAt = first.StartedAt, first.EndedAt
	if got != first {
		t.Errorf("got  %+v\nwant %+v", got, first)
	}

	second, err := scans.Save(ctx, domain.NewScanRun(domain.ScanFromApp, start)) // same date
	must(t, err)
	last, err := scans.List(ctx, 1)
	must(t, err)
	if len(last) != 1 || last[0].ID != second.ID || !last[0].EndedAt.IsZero() {
		t.Errorf("got %+v", last)
	}
	must(t, scans.Prune(ctx, 1))
	if _, err := scans.Get(ctx, first.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}
