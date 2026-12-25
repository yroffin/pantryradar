package pocketbase

import (
	"context"
	"errors"
	"reflect"
	"strings"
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
	created, err := store.Save(ctx, domain.Reading{Receipt: r, Sources: domain.Sources{PDF: []byte("%PDF-1.4"), Text: "raw"}, ReaderVersion: 1, At: r.PurchasedAt})
	must(t, err)
	again, err := store.Save(ctx, domain.Reading{Receipt: r})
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
	if _, err := store.Save(ctx, domain.Reading{Receipt: r}); err == nil {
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
	products := Products{App: app}
	soft, err := products.Save(ctx, domain.Product{Name: "beurre doux 250g", ItemID: butter.ID})
	must(t, err)
	if _, err := products.Save(ctx, domain.Product{Name: "BEURRE DOUX 250G", ItemID: butter.ID}); err == nil {
		t.Error("two products cannot share a name")
	}
	if _, err := products.Save(ctx, domain.Product{Name: "sans famille"}); err == nil {
		t.Error("a product needs a family")
	}
	must(t, labels.Assign(ctx, "BEURRE", soft.ID))
	must(t, labels.Assign(ctx, "SAC", ""))
	links, err := labels.List(ctx)
	must(t, err)
	if links["BEURRE"] != soft.ID || len(links) != 2 {
		t.Errorf("got %v", links)
	}

	list := ShoppingList{App: app}
	must(t, list.Put(ctx, domain.ListEntry{ItemID: butter.ID, AddedAt: time.Now()}))
	must(t, list.Put(ctx, domain.ListEntry{ItemID: butter.ID, ProductID: soft.ID, AddedAt: time.Now(), Done: true}))
	entries, err := list.List(ctx)
	must(t, err)
	if len(entries) != 1 || !entries[0].Done || entries[0].ProductID != soft.ID {
		t.Errorf("got %+v", entries)
	}
	must(t, labels.Forget(ctx, domain.Removal{Labels: []string{"BEURRE", "GHOST"}, ProductIDs: []string{soft.ID}}))
	links, err = labels.List(ctx)
	must(t, err)
	entries, err = list.List(ctx)
	must(t, err)
	if len(links) != 1 || len(entries) != 1 || entries[0].ProductID != "" {
		t.Errorf("the entry outlives its product: %v, %+v", links, entries)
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
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportFailed, Error: "x", At: time.Now()}, domain.Sources{Mail: []byte("raw mail"), PDF: []byte("%PDF-1.4"), Text: "raw"}))
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportDone, At: time.Now()}, domain.Sources{}))
	traces, err := imports.List(ctx)
	must(t, err)
	if len(traces) != 1 || traces[0].Status != domain.ImportDone || traces[0].Error != "" {
		t.Errorf("got %+v", traces)
	}
}

func TestSourcesOfAMail(t *testing.T) {
	imports := Imports{App: newApp(t)}
	want := domain.Sources{Mail: []byte("raw mail"), PDF: []byte("%PDF-1.4\x00\xff"), Text: strings.Repeat("ligne €\n", 5000),
		Subject: "Votre ticket", SentAt: time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)}
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportFailed, Error: "x", At: time.Now()}, want))
	trace, err := imports.Find(ctx, "m")
	must(t, err)
	if trace.Subject != want.Subject || !trace.SentAt.Equal(want.SentAt) {
		t.Errorf("got %q, %v", trace.Subject, trace.SentAt)
	}
	if len(trace.Kept) != 3 {
		t.Errorf("kept %v", trace.Kept)
	}
	for kind, content := range map[domain.SourceKind]string{
		domain.SourceMail: string(want.Mail), domain.SourcePDF: string(want.PDF), domain.SourceText: want.Text,
	} {
		got, err := imports.Source(ctx, trace.ID, kind)
		must(t, err)
		if string(got) != content {
			t.Errorf("%s: got %q", kind, got)
		}
	}
	if _, err := imports.Source(ctx, trace.ID, "status"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
	if _, err := imports.Find(ctx, "ghost"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestInvalidatedReceipts(t *testing.T) {
	app := newApp(t)
	store, imports := Receipts{App: app}, Imports{App: app}
	reading := func(number string, labels ...string) domain.Reading {
		r := domain.Receipt{Number: number, PurchasedAt: time.Date(2026, 12, len(number), 17, 0, 0, 0, time.UTC)}
		for _, l := range labels {
			r.Lines = append(r.Lines, domain.Line{Label: l, Quantity: 1})
		}
		return domain.Reading{Receipt: r, Sources: domain.Sources{PDF: []byte("%PDF " + number), Text: number}, ReaderVersion: 1, At: r.PurchasedAt}
	}
	for _, r := range []domain.Reading{reading("1", "A", "B"), reading("22", "C")} {
		_, err := store.Save(ctx, r)
		must(t, err)
	}
	must(t, imports.Record(ctx, domain.MailImport{MessageID: "m", Status: domain.ImportDone, ReceiptNumber: "1", At: time.Now()}, domain.Sources{}))
	must(t, store.Invalidate(ctx, "1"))
	must(t, store.Invalidate(ctx, "1"))

	counting, err := store.List(ctx)
	must(t, err)
	everything, err := store.All(ctx)
	must(t, err)
	if len(counting) != 1 || counting[0].Number != "22" || len(everything) != 2 || everything[0].Number != "22" || !everything[1].Invalidated {
		t.Errorf("got %+v then %+v", counting, everything)
	}

	must(t, store.Refuse(ctx, "1", "why", 1, time.Now()))
	if err := store.Replace(ctx, "1", reading("22", "X")); !errors.Is(err, domain.ErrNumberTaken) {
		t.Errorf("got %v", err)
	}
	if err := store.Replace(ctx, "1", reading("333", "X", "")); err == nil {
		t.Error("a line without label must be refused")
	}
	old, err := store.Get(ctx, "1")
	must(t, err)
	if !old.Invalidated || old.Problem != "why" || len(old.Lines) != 2 || old.Lines[1].Label != "B" {
		t.Errorf("a failure must lose nothing: %+v", old)
	}

	must(t, store.Replace(ctx, "1", reading("333", "X")))
	got, err := store.Get(ctx, "333")
	must(t, err)
	pdf, err := store.PDF(ctx, "333")
	must(t, err)
	if got.Invalidated || got.Problem != "" || len(got.Lines) != 1 || got.Text != "333" || string(pdf) != "%PDF 333" {
		t.Errorf("got %+v, %q", got, pdf)
	}
	if _, err := store.Get(ctx, "1"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
	trace, err := imports.Find(ctx, "m")
	must(t, err)
	if trace.ReceiptNumber != "333" {
		t.Errorf("the mail must follow its receipt: %+v", trace)
	}
	if err := store.Invalidate(ctx, "ghost"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestScans(t *testing.T) {
	scans := Scans{App: newApp(t)}
	start := time.Date(2026, 12, 23, 22, 15, 0, 0, time.UTC)
	run := domain.NewScanRun(domain.ScanFromSchedule, start)
	run.Steps[domain.StepOpen] = domain.StepProgress{State: domain.StepDone, Duration: 1500 * time.Millisecond}
	first, err := scans.Save(ctx, run)
	must(t, err)
	first.Counts = domain.ScanCounts{Found: 7, New: 6, Read: 5, Unreadable: 1, Imported: 3, Known: 2, Removed: 4, Reread: 8, StillInvalid: 9}
	first.Met(domain.Shop{Retailer: domain.RetailerCarrefour, Banner: domain.BannerMarket})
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
	if !reflect.DeepEqual(got, first) {
		t.Errorf("got  %+v\nwant %+v", got, first)
	}

	second, err := scans.Save(ctx, domain.NewUploadRun(start)) // same date
	must(t, err)
	last, err := scans.List(ctx, 1)
	must(t, err)
	if len(last) != 1 || last[0].Origin != domain.ScanFromUpload || last[0].Shops != nil || last[0].ID != second.ID || !last[0].EndedAt.IsZero() {
		t.Errorf("got %+v", last)
	}
	must(t, scans.Prune(ctx, 1))
	if _, err := scans.Get(ctx, first.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestABatchOfLabelsIsAllOrNothing(t *testing.T) {
	app := newApp(t)
	labels := Labels{App: app}
	count := func() [3]int {
		links, err := labels.List(ctx)
		must(t, err)
		products, err := Products{App: app}.List(ctx)
		must(t, err)
		items, err := Items{App: app}.List(ctx)
		must(t, err)
		return [3]int{len(links), len(products), len(items)}
	}
	batch := []domain.Placement{
		{Label: "BEURRE", Product: domain.Product{Name: "beurre 250g"}, Family: "crémerie"},
		{Label: "BEURRE (T)", Product: domain.Product{Name: "beurre 250g"}, Family: "crémerie"},
		{Label: "LAIT", Product: domain.Product{Name: "lait 1l"}, Family: "Cremerie"},
	}
	must(t, labels.Assign(ctx, "LAIT", "")) // someone was faster: the last row fails
	if err := labels.AssignAll(ctx, batch); err == nil {
		t.Fatal("a label already sorted must be refused")
	}
	if got := count(); got != [3]int{1, 0, 0} {
		t.Fatalf("half a batch was kept: %v", got)
	}
	must(t, labels.Forget(ctx, domain.Removal{Labels: []string{"LAIT"}}))
	must(t, labels.AssignAll(ctx, batch))
	if got := count(); got != [3]int{3, 2, 1} {
		t.Errorf("got %v", got)
	}
}
