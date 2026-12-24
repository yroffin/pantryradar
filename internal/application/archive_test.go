package application

import (
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func (h *house) archive() *Archive { return NewArchive(fakeReceipts{h.store}, fakeImports{h.store}) }

func TestAnInvalidatedReceiptCountsNowhere(t *testing.T) {
	h := newHouse(10, receipt(1, "BEURRE"))
	must(t, h.archive().Invalidate(ctx, "r-1"))
	uses, err := h.sorting.Unsorted(ctx)
	must(t, err)
	overview, err := h.insights.Overview(ctx)
	must(t, err)
	if len(uses) != 0 || overview.Receipts != 0 {
		t.Errorf("got %+v, %+v", uses, overview)
	}
	all, err := h.archive().List(ctx)
	must(t, err)
	if len(all) != 1 || !all[0].Invalidated {
		t.Errorf("it must stay in the archive: %+v", all)
	}
}

func TestTheNextCollectionReadsAnInvalidatedReceiptAgain(t *testing.T) {
	h := newHouse(10)
	h.mail("m", receipt(1, "BEURE"))
	h.scan(t)
	h.mailbox.mails = nil // the mail was deleted since
	must(t, h.archive().Invalidate(ctx, "r-1"))
	h.reader.receipts["r-1"] = receipt(1, "BEURRE", "CAFE")
	r := h.scan(t)
	if r.Status != domain.ScanDone || r.Counts != (domain.ScanCounts{Reread: 1}) {
		t.Errorf("got %+v", r)
	}
	got, err := h.archive().Get(ctx, "r-1")
	must(t, err)
	if got.Invalidated || len(got.Lines) != 2 || len(got.Mails) != 1 || len(h.receipts) != 1 {
		t.Errorf("got %+v", got)
	}
	if r := h.scan(t); r.Counts != (domain.ScanCounts{}) {
		t.Errorf("a valid receipt must not be read again: %+v", r)
	}
}

func TestAFailedNewReadingLosesNothing(t *testing.T) {
	h := newHouse(10)
	h.mail("m", receipt(1, "BEURRE"))
	h.scan(t)
	must(t, h.archive().Invalidate(ctx, "r-1"))
	delete(h.reader.receipts, "r-1")
	r := h.scan(t)
	if r.Status != domain.ScanIncomplete || r.Counts != (domain.ScanCounts{Found: 1, StillInvalid: 1}) {
		t.Errorf("got %+v", r)
	}
	got, err := h.archive().Get(ctx, "r-1")
	must(t, err)
	if !got.Invalidated || got.Problem == "" || len(got.Lines) != 1 {
		t.Errorf("got %+v", got)
	}
	if r := h.scan(t); r.Counts.StillInvalid != 0 {
		t.Errorf("the same reader must not try again: %+v", r)
	}
	must(t, h.archive().Invalidate(ctx, "r-1"))
	if r := h.scan(t); r.Counts.StillInvalid != 1 {
		t.Errorf("invalidating again asks for a new reading: %+v", r)
	}
	h.reader.version = 2
	h.reader.receipts["r-1"] = receipt(1, "BEURRE")
	if r := h.scan(t); r.Counts.Reread != 1 {
		t.Errorf("a newer reader must try again: %+v", r)
	}
}

func TestAReceiptWithoutPDFStaysInvalidated(t *testing.T) {
	h := newHouse(10, receipt(1, "BEURRE"))
	must(t, h.archive().Invalidate(ctx, "r-1"))
	if r := h.scan(t); r.Counts.StillInvalid != 1 || h.archived["r-1"].Problem == "" {
		t.Errorf("got %+v", r)
	}
}

func TestANewReadingMayChangeTheNumber(t *testing.T) {
	h := newHouse(10)
	h.mail("m", receipt(1, "BEURRE"))
	h.mail("n", receipt(3, "CAFE"))
	h.scan(t)
	must(t, h.archive().Invalidate(ctx, "r-1"))
	h.reader.receipts["r-1"] = receipt(3, "BEURRE") // the number of the other receipt
	if r := h.scan(t); r.Counts.StillInvalid != 1 || h.archived["r-1"].Problem != domain.ErrNumberTaken.Error() {
		t.Errorf("got %+v", r)
	}
	must(t, h.archive().Invalidate(ctx, "r-1"))
	h.reader.receipts["r-1"] = receipt(2, "BEURRE")
	h.scan(t)
	if _, err := h.archive().Get(ctx, "r-2"); err != nil || len(h.receipts) != 2 {
		t.Errorf("got %v and %d receipts", err, len(h.receipts))
	}
}

func TestImportingTheMailReplacesAnInvalidatedReceipt(t *testing.T) {
	h := newHouse(10)
	h.mail("m", receipt(1, "BEURE"))
	h.scan(t)
	mails := h.mailbox.mails

	h.reader.receipts["r-1"] = receipt(1, "BEURRE")
	result, err := h.importer.ImportMails(ctx, mails)
	must(t, err)
	if result != (ImportResult{Known: 1}) || h.receipts[0].Lines[0].Label != "BEURE" {
		t.Errorf("a valid receipt must not change: %+v, %+v", result, h.receipts)
	}

	must(t, h.archive().Invalidate(ctx, "r-1"))
	h.reader.receipts["r-1"] = receipt(2, "BEURRE") // another number: the mail tells which receipt it was
	result, err = h.importer.ImportMails(ctx, mails)
	must(t, err)
	if result != (ImportResult{Reread: 1}) || len(h.receipts) != 1 || h.receipts[0].Number != "r-2" {
		t.Errorf("got %+v, %+v", result, h.receipts)
	}

	must(t, h.archive().Invalidate(ctx, "r-2"))
	delete(h.reader.receipts, "r-1")
	result, err = h.importer.ImportMails(ctx, mails)
	must(t, err)
	if result != (ImportResult{Failed: 1}) || h.archived["r-2"].Problem == "" || h.imports[0].ReceiptNumber != "r-2" {
		t.Errorf("got %+v, %+v, %+v", result, h.archived, h.imports)
	}
}
