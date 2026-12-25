package application

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// scan runs a collection to its end.
func (h *house) scan(t *testing.T) domain.ScanRun {
	t.Helper()
	run, err := h.collect.Start(ctx, domain.ScanFromApp, nil)
	must(t, err)
	h.collect.Wait()
	run, err = h.collect.Get(ctx, run.ID)
	must(t, err)
	return run
}

func states(r domain.ScanRun) string {
	out := ""
	for _, s := range r.Steps {
		out += string(s.State) + " "
	}
	return out
}

func TestCollectImportsEachReceiptOnce(t *testing.T) {
	h := newHouse(10)
	h.mail("a", receipt(1, "BEURRE"))
	h.mail("b", receipt(1, "BEURRE")) // the same receipt, sent again
	r := h.scan(t)
	if r.Status != domain.ScanDone || r.Counts != (domain.ScanCounts{Found: 2, New: 2, Read: 2, Imported: 1, Known: 1}) || len(h.receipts) != 1 {
		t.Errorf("got %+v and %d receipts", r, len(h.receipts))
	}
	if states(r) != "done done done done done " || r.EndedAt.IsZero() {
		t.Errorf("got %+v", r)
	}
	h.mailbox.read = nil
	r = h.scan(t)
	if len(h.mailbox.read) != 0 || r.Counts != (domain.ScanCounts{Found: 2}) || states(r) != "done done done done done " {
		t.Errorf("read again: %v, %+v", h.mailbox.read, r)
	}
}

func TestCollectWithAnUnreadableMailIsIncomplete(t *testing.T) {
	h := newHouse(10)
	h.mailbox.mails = []domain.Mail{{MessageID: "bad", Raw: []byte("?")}}
	h.mail("good", receipt(1, "BEURRE"))
	r := h.scan(t)
	if r.Status != domain.ScanIncomplete || r.Counts != (domain.ScanCounts{Found: 2, New: 2, Read: 1, Unreadable: 1, Imported: 1}) {
		t.Errorf("got %+v", r)
	}
	if h.imports[0].Status != domain.ImportFailed || h.imports[0].Error == "" {
		t.Errorf("the failure must be recorded: %+v", h.imports[0])
	}
}

func TestFailedMailsAreReadAgainByANewReader(t *testing.T) {
	h := newHouse(10)
	h.mailbox.mails = []domain.Mail{{MessageID: "m", Raw: []byte("r-1")}}
	h.scan(t)
	h.reader.receipts["r-1"] = receipt(1, "BEURRE")
	h.mailbox.read = nil
	h.scan(t)
	if len(h.mailbox.read) != 0 {
		t.Error("the same reader must not try again")
	}
	h.reader.version = 2
	if r := h.scan(t); r.Counts.Imported != 1 || h.imports[0].Status != domain.ImportDone {
		t.Errorf("got %+v, %+v", r, h.imports[0])
	}
}

func TestASettingMakesRefusedMailsReadAgain(t *testing.T) {
	h := newHouse(10)
	h.mailbox.mails = []domain.Mail{{MessageID: "m", Raw: []byte("r-1")}, {MessageID: "n", Raw: []byte("r-2")}}
	h.scan(t)
	h.reader.receipts["r-1"] = receipt(1, "BEURRE")
	h.reader.accepts = h.imports[0].Error
	h.mailbox.read = nil
	if r := h.scan(t); r.Counts.Imported != 1 || len(h.mailbox.read) != 1 {
		t.Errorf("only the mail refused for this reason is read again: %+v, %v", r, h.mailbox.read)
	}
	h.mailbox.read = nil
	h.scan(t)
	if len(h.mailbox.read) != 0 {
		t.Error("a mail imported is not read again")
	}
}

func TestOneCollectionAcceptsMailsWithoutDMARC(t *testing.T) {
	h := newHouse(10)
	h.mailbox.mails = []domain.Mail{{MessageID: "m", Raw: []byte("r-1")}, {MessageID: "n", Raw: []byte("r-2")}}
	h.scan(t)
	h.reader.receipts["r-1"] = receipt(1, "BEURRE")
	h.reader.signed = h.imports[0].Error
	if r := h.scan(t); r.Counts.New != 0 || len(h.reader.asked) != 0 {
		t.Fatalf("an ordinary collection must not accept them: %+v, %v", r, h.reader.asked)
	}
	_, err := h.collect.StartWithoutDMARC(ctx, nil)
	must(t, err)
	h.collect.Wait()
	trace, err := fakeImports{h.store}.Find(ctx, "m")
	must(t, err)
	if len(h.reader.asked) != 1 || h.reader.asked[0] != "m" || trace.Status != domain.ImportDone {
		t.Errorf("got %v, %+v", h.reader.asked, trace)
	}
	h.mailbox.mails = append(h.mailbox.mails, domain.Mail{MessageID: "o", Raw: []byte("r-3")})
	h.scan(t)
	if len(h.reader.asked) != 1 {
		t.Error("the choice must not outlive its collection")
	}
}

func TestCollectWithoutMailbox(t *testing.T) {
	h := newHouse(10)
	u := NewCollect(nil, h.importer, fakeScans{h.store}, h.clock)
	if _, err := u.Start(ctx, domain.ScanFromApp, nil); !errors.Is(err, domain.ErrNoMailbox) || len(h.scans) != 0 {
		t.Errorf("got %v", err)
	}
}

func TestCollectOutlivesItsRequestAndShowsItsProgress(t *testing.T) {
	h := newHouse(10)
	h.mailbox.gate = make(chan struct{})
	h.mail("a", receipt(1, "BEURRE"))
	h.mail("b", receipt(2, "BEURRE"))
	request, leave := context.WithCancel(ctx)
	run, err := h.collect.Start(request, domain.ScanFromApp, nil) // no mail can be read yet
	must(t, err)
	leave()

	for _, origin := range []domain.ScanOrigin{domain.ScanFromApp, domain.ScanFromSchedule} {
		if _, err := h.collect.Start(ctx, origin, nil); !errors.Is(err, domain.ErrBusy) {
			t.Errorf("a second collection must be refused, got %v", err)
		}
	}

	h.mailbox.gate <- struct{}{}
	deadline := time.Now().Add(5 * time.Second)
	for {
		now, err := h.collect.Get(ctx, run.ID)
		must(t, err)
		if now.Counts.Imported == 1 {
			if now.Status != domain.ScanRunning || now.Counts.New != 2 || states(now) != "done done running running waiting " {
				t.Errorf("got %+v", now)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("no progress: %+v", now)
		}
		time.Sleep(time.Millisecond)
	}
	h.mailbox.gate <- struct{}{}
	h.collect.Wait()
	runs, err := h.collect.List(ctx, 10)
	must(t, err)
	if len(runs) != 1 || runs[0].Status != domain.ScanDone || runs[0].Counts.Imported != 2 {
		t.Errorf("got %+v", runs)
	}
}

func TestARefusedSignInStopsTheCollection(t *testing.T) {
	h := newHouse(10)
	h.mailbox.openErr = errors.New("refused")
	r := h.scan(t)
	if r.Status != domain.ScanFailed || r.Error != "refused" || states(r) != "failed skipped skipped skipped skipped " {
		t.Errorf("got %+v", r)
	}
}

func TestAFailureKeepsWhatWasImported(t *testing.T) {
	h := newHouse(10)
	butter, _ := fakeItems{h.store}.Save(ctx, domain.Item{Name: "Beurre", Kind: domain.KindCyclic})
	product, _ := fakeProducts{h.store}.Save(ctx, domain.Product{Name: "beurre 250g", ItemID: butter.ID})
	h.labels["BEURRE"] = product.ID
	must(t, h.shopping.Add(ctx, butter.ID, ""))
	h.mail("a", receipt(12, "BEURRE"))
	h.mail("b", receipt(13, "BEURRE"))
	h.mailbox.failAt = "b"
	r := h.scan(t)
	if r.Status != domain.ScanFailed || r.Error != "connection lost" || states(r) != "done done failed done done " {
		t.Errorf("got %+v", r)
	}
	if len(h.receipts) != 1 || len(h.entries) != 0 || r.Counts.Removed != 1 {
		t.Errorf("receipts %d, list %v, %+v", len(h.receipts), h.entries, r.Counts)
	}
}

func TestAStopOfTheServerEndsTheCollection(t *testing.T) {
	h := newHouse(10)
	h.mailbox.gate = make(chan struct{})
	h.mail("a", receipt(1, "BEURRE"))
	run, err := h.collect.Start(ctx, domain.ScanFromSchedule, nil)
	must(t, err)
	h.collect.Stop(ctx)
	r, err := h.collect.Get(ctx, run.ID)
	must(t, err)
	if r.Status != domain.ScanFailed || r.Error != domain.ErrInterrupted.Error() || r.Origin != domain.ScanFromSchedule {
		t.Errorf("got %+v", r)
	}
}

func TestRecoverClosesWhatABrutalStopLeft(t *testing.T) {
	h := newHouse(10)
	left := domain.NewScanRun(domain.ScanFromApp, day(9))
	left.Steps[domain.StepOpen].State = domain.StepDone
	left.Steps[domain.StepSearch].State = domain.StepRunning
	left, err := fakeScans{h.store}.Save(ctx, left)
	must(t, err)
	must(t, h.collect.Recover(ctx))
	r, err := h.collect.Get(ctx, left.ID)
	must(t, err)
	if r.Status != domain.ScanFailed || r.Error == "" || states(r) != "done failed skipped skipped skipped " {
		t.Errorf("got %+v", r)
	}
	if r := h.scan(t); r.Status != domain.ScanDone {
		t.Errorf("a new collection must run: %+v", r)
	}
}

type panicReader struct{ fakeReader }

func (*panicReader) Read(context.Context, domain.Mail) (domain.Receipt, domain.Sources, error) {
	panic("bug")
}

func TestABugOnAMailDoesNotStopTheApp(t *testing.T) {
	h := newHouse(10)
	h.mail("a", receipt(1, "BEURRE"))
	h.importer.reader = &panicReader{}
	r := h.scan(t)
	if r.Status != domain.ScanFailed || r.Error != "unexpected error: bug" || r.Steps[domain.StepRead].State != domain.StepFailed {
		t.Errorf("got %+v", r)
	}
	h.scan(t) // not stuck
}

func TestOldCollectionsAreDeleted(t *testing.T) {
	h := newHouse(10)
	h.mail("a", receipt(1, "BEURRE"))
	for i := range domain.ScanHistory {
		h.scans = append(h.scans, domain.ScanRun{ID: fmt.Sprintf("old-%d", i), Status: domain.ScanDone})
	}
	h.scan(t)
	if len(h.scans) != domain.ScanHistory || h.scans[0].ID != "old-1" || len(h.receipts) != 1 || len(h.imports) != 1 {
		t.Errorf("got %d collections from %s", len(h.scans), h.scans[0].ID)
	}
}
