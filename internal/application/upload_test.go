package application

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func (h *house) upload() *Upload { return NewUpload(h.collect, fakeLabels{h.store}) }

// file is what the reader finds in a file of this content.
func (h *house) file(r domain.Receipt) []byte {
	h.reader.receipts[r.Number] = r
	return []byte(r.Number)
}

func fourgon(n int, labels ...string) domain.Receipt {
	r := receipt(n, labels...)
	r.Retailer = domain.RetailerFourgon
	return r
}

func uploadStates(files []UploadedFile) string {
	var out []string
	for _, f := range files {
		out = append(out, string(f.State))
	}
	return strings.Join(out, " ")
}

func TestTheAnalysisTellsWhatEachFileIsAndWritesNothing(t *testing.T) {
	h := newHouse(20, receipt(1, "BEURRE"), receipt(2, "LAIT"))
	h.labels["BEURRE"], h.labels["SAC"] = "p", "" // one sorted, one ignored
	must(t, fakeReceipts{h.store}.Invalidate(ctx, "r-2"))
	h.reader.failed = map[string]domain.Receipt{"torn": {Retailer: domain.RetailerFourgon}}
	fresh := h.file(fourgon(9, "PENNE", "BEURRE", "SAC", "PENNE"))
	receipts, archived := slices.Clone(h.receipts), maps.Clone(h.archived)
	got, err := h.upload().Analyse(ctx, [][]byte{fresh, h.file(receipt(1, "BEURRE")), h.file(receipt(2, "LAIT")),
		[]byte("torn"), []byte("private"), fresh, make([]byte, MaxUploadSize+1)})
	must(t, err)
	if uploadStates(got) != "ready known ready refused unknown known refused" {
		t.Fatalf("got %s", uploadStates(got))
	}
	if !slices.Equal(got[0].NewLabels, []string{"PENNE"}) || got[0].Replaces || !got[2].Replaces {
		t.Errorf("got %+v and %+v", got[0], got[2])
	}
	if got[3].Reason != "cannot read torn" || got[3].Receipt.Retailer != domain.RetailerFourgon || got[6].Reason != "the file is too big" {
		t.Errorf("got %+v and %+v", got[3], got[6])
	}
	if !reflect.DeepEqual(receipts, h.receipts) || !reflect.DeepEqual(archived, h.archived) || len(h.scans) != 0 || len(h.imports) != 0 {
		t.Error("the analysis must leave no trace")
	}
}

func TestLoadingWritesReceiptsLikeTheOthers(t *testing.T) {
	h := newHouse(20, from(receipt(2, "LAIT"), domain.RetailerU, domain.ChannelShopMail))
	must(t, fakeReceipts{h.store}.Invalidate(ctx, "r-2"))
	again := receipt(2, "LAIT", "OEUFS")
	again.Retailer = domain.RetailerU
	var ended domain.ScanRun
	h.mailbox = nil // not needed
	got, err := h.upload().Load(ctx, [][]byte{h.file(fourgon(9, "PENNE")), h.file(again), []byte("private"), h.file(fourgon(9, "PENNE"))},
		func(run domain.ScanRun, err error) { ended = run; must(t, err) })
	must(t, err)
	if uploadStates(got) != "loaded loaded unknown known" {
		t.Fatalf("got %s", uploadStates(got))
	}
	archive := fakeReceipts{h.store}
	loaded, err := archive.Get(ctx, "r-9")
	must(t, err)
	if loaded.Channel != domain.ChannelUpload || h.pdfs["r-9"] != "r-9" {
		t.Errorf("got %+v", loaded)
	}
	// It takes the place of the invalidated one, and keeps the way that one first came.
	replaced, err := archive.Get(ctx, "r-2")
	must(t, err)
	if replaced.Invalidated || len(replaced.Lines) != 2 || replaced.Channel != domain.ChannelShopMail {
		t.Errorf("got %+v", replaced)
	}
	if ended.Origin != domain.ScanFromUpload || ended.Status != domain.ScanIncomplete || states(ended) != "skipped skipped done done done " ||
		ended.Counts != (domain.ScanCounts{Found: 4, New: 4, Read: 3, Unreadable: 1, Imported: 1, Known: 1, Reread: 1}) ||
		!slices.Equal(ended.Shops, []domain.Shop{{Retailer: domain.RetailerFourgon}, {Retailer: domain.RetailerU}}) {
		t.Errorf("got %+v", ended)
	}
	if len(h.scans) != 1 || !reflect.DeepEqual(h.scans[0], ended) {
		t.Errorf("the history must hold it: %+v", h.scans)
	}

	// Invalidated, it is read again from its file.
	must(t, archive.Invalidate(ctx, "r-9"))
	if done, err := h.importer.reread(ctx, "r-9"); err != nil || !done {
		t.Errorf("got %v, %v", done, err)
	}
}

func TestLoadingSettlesTheList(t *testing.T) {
	h := newHouse(20, receipt(1, "BEURRE"))
	product, err := h.sorting.Assign(ctx, "BEURRE", "beurre doux", "beurre")
	must(t, err)
	h.entries = []domain.ListEntry{{ItemID: product.ItemID, AddedAt: day(5)}}
	_, err = h.upload().Load(ctx, [][]byte{h.file(fourgon(9, "BEURRE"))}, nil)
	must(t, err)
	if len(h.entries) != 0 || h.scans[0].Counts.Removed != 1 {
		t.Errorf("got %+v, %+v", h.entries, h.scans[0].Counts)
	}
}

func TestLoadingWaitsForACollectionToEnd(t *testing.T) {
	h := newHouse(20)
	h.mail("a", receipt(1, "BEURRE"))
	h.mailbox.gate = make(chan struct{})
	_, err := h.collect.Start(ctx, domain.ScanFromApp, nil)
	must(t, err)
	files := [][]byte{h.file(fourgon(9, "PENNE"))}
	if _, err := h.upload().Load(ctx, files, nil); !errors.Is(err, domain.ErrBusy) {
		t.Errorf("got %v", err)
	}
	h.mailbox.gate <- struct{}{}
	h.collect.Wait()
	if _, err := h.upload().Load(ctx, files, nil); err != nil {
		t.Errorf("got %v", err)
	}
	h.mailbox.gate = nil
	if h.scan(t).Status != domain.ScanDone {
		t.Error("a collection must be possible after a loading")
	}
}

func TestTheNumberOfFilesIsLimited(t *testing.T) {
	h := newHouse(20)
	for _, files := range [][][]byte{nil, make([][]byte, MaxUploadFiles+1)} {
		var invalid domain.InvalidError
		if _, err := h.upload().Analyse(ctx, files); !errors.As(err, &invalid) {
			t.Errorf("got %v", err)
		}
		if _, err := h.upload().Load(ctx, files, nil); !errors.As(err, &invalid) {
			t.Errorf("got %v", err)
		}
	}
	if len(h.scans) != 0 {
		t.Error("nothing was loaded")
	}
}

func TestTheNameSuggestedForLeFourgonHasNoBrand(t *testing.T) {
	other := receipt(8, "Riz [1kg] [Marque]")
	other.Retailer = domain.RetailerU
	h := newHouse(20, fourgon(9, "Lait entier [1l] [Le Fourgon]", "Lait entier [1l] [Autre]"), other)
	uses, err := h.sorting.Unsorted(ctx)
	must(t, err)
	got := map[string][2]string{}
	for _, u := range uses {
		got[u.Label] = [2]string{u.Product, u.Family}
	}
	if got["Lait entier [1l] [Le Fourgon]"] != [2]string{"lait entier 1l", "lait"} || got["Riz [1kg] [Marque]"][0] != "riz marque 1kg" {
		t.Errorf("got %v", got)
	}
	// Once sorted under another name, the same product of another brand joins it.
	_, err = h.sorting.Assign(ctx, "Lait entier [1l] [Le Fourgon]", "lait en bouteille", "lait")
	must(t, err)
	uses, err = h.sorting.Unsorted(ctx)
	must(t, err)
	for _, u := range uses {
		if u.Label == "Lait entier [1l] [Autre]" && u.Product != "lait en bouteille" {
			t.Errorf("got %+v", u)
		}
	}
}
