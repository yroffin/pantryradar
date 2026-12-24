package application

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func from(r domain.Receipt, retailer domain.Retailer, channel domain.Channel) domain.Receipt {
	r.Retailer, r.Channel = retailer, channel
	return r
}

// twoShops buys BEURRE in both shops, and COLA at Carrefour.
func twoShops(t *testing.T) (*house, string) {
	t.Helper()
	h := newHouse(20,
		from(receipt(1, "BEURRE"), domain.RetailerU, domain.ChannelShopMail),
		from(receipt(5, "BEURRE"), domain.RetailerU, domain.ChannelShopMail),
		from(receipt(9, "BEURRE", "BEURRE DOUX"), domain.RetailerCarrefour, domain.ChannelForwarded))
	for _, label := range []string{"BEURRE", "BEURRE DOUX"} {
		if _, err := h.sorting.Assign(t.Context(), label, "beurre doux 250g", "beurre"); err != nil {
			t.Fatal(err)
		}
	}
	return h, h.items[0].ID
}

func sourcesOf(t *testing.T, h *house, itemID string) []LabelSource {
	t.Helper()
	insight, err := h.insights.Item(t.Context(), itemID)
	if err != nil {
		t.Fatal(err)
	}
	var out []LabelSource
	for _, p := range insight.Products {
		out = append(out, p.Sources...)
	}
	return out
}

func TestSourcesOfAProduct(t *testing.T) {
	h, id := twoShops(t)
	want := []LabelSource{
		{Label: "BEURRE", Retailer: domain.RetailerCarrefour, Count: 1, LastReceipt: "r-9", LastAt: day(9)},
		{Label: "BEURRE", Retailer: domain.RetailerU, Count: 2, LastReceipt: "r-5", LastAt: day(5)},
		{Label: "BEURRE DOUX", Retailer: domain.RetailerCarrefour, Count: 1, LastReceipt: "r-9", LastAt: day(9)},
	}
	if got := sourcesOf(t, h, id); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}

	// They follow the receipts and the sorting at once.
	if err := (fakeReceipts{h.store}).Invalidate(t.Context(), "r-5"); err != nil {
		t.Fatal(err)
	}
	if err := h.sorting.Forget(t.Context(), []string{"BEURRE DOUX"}); err != nil {
		t.Fatal(err)
	}
	want = want[:2]
	want[1].Count, want[1].LastReceipt, want[1].LastAt = 1, "r-1", day(1)
	if got := sourcesOf(t, h, id); !slices.Equal(got, want) {
		t.Errorf("got %+v", got)
	}
}

func TestSourcesChangeNothingElse(t *testing.T) {
	h, id := twoShops(t)
	one, _ := twoShops(t)
	for i := range one.receipts {
		one.receipts[i].Retailer = domain.RetailerU
	}
	a, err := h.insights.Item(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	b, err := one.insights.Item(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Products {
		a.Products[i].Sources, b.Products[i].Sources = nil, nil
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("got %+v and %+v", a, b)
	}
}

func TestLabelsToSortTellTheirShops(t *testing.T) {
	const cut = "300G BISCUITS CUILLE" // 20 characters
	h := newHouse(20,
		from(receipt(1, cut, "TOMATE GRAPPE FRANCE"), domain.RetailerU, domain.ChannelShopMail),
		from(receipt(5, cut, "TUC SALE", "375G FERRERO ROCHE", "85G 3DS BUG BACON"), domain.RetailerCarrefour, domain.ChannelForwarded))
	unsorted, err := h.sorting.Unsorted(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Unsorted{}
	for _, u := range unsorted {
		got[u.Label] = u
	}
	if u := got[cut]; !slices.Equal(u.Retailers, []domain.Retailer{domain.RetailerCarrefour, domain.RetailerU}) || !slices.Equal(u.ToCheck, []string{"cuille"}) {
		t.Errorf("got %+v", u)
	}
	if u := got["375G FERRERO ROCHE"]; !slices.Equal(u.ToCheck, []string{"roche"}) { // 18 characters
		t.Errorf("got %+v", u)
	}
	for _, label := range []string{"TOMATE GRAPPE FRANCE", "TUC SALE", "85G 3DS BUG BACON"} { // 17 for the last
		if u := got[label]; len(u.Retailers) != 1 || len(u.ToCheck) != 0 {
			t.Errorf("got %+v", u)
		}
	}
}

func TestAReceiptKeepsItsFirstChannel(t *testing.T) {
	h := newHouse(20)
	r := receipt(1, "A")
	mails := fakeImports{h.store}
	importMail := func(id string, channel domain.Channel) ImportResult {
		t.Helper()
		h.reader.receipts[r.Number] = from(r, domain.RetailerU, channel)
		result, err := h.importer.ImportMails(t.Context(), []domain.Mail{{MessageID: id, Raw: []byte(r.Number)}})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	channelOf := func() domain.Channel {
		t.Helper()
		got, err := (fakeReceipts{h.store}).Get(t.Context(), r.Number)
		if err != nil {
			t.Fatal(err)
		}
		return got.Channel
	}
	importMail("shop", domain.ChannelShopMail)
	if result := importMail("ours", domain.ChannelForwarded); result.Known != 1 || channelOf() != domain.ChannelShopMail {
		t.Errorf("got %+v, %q", result, channelOf())
	}
	if trace, err := mails.Find(t.Context(), "ours"); err != nil || trace.Channel != domain.ChannelForwarded || trace.Retailer != domain.RetailerU {
		t.Errorf("got %+v, %v", trace, err)
	}

	// Read again, from another mail then from its PDF.
	invalidate := func() {
		t.Helper()
		if err := (fakeReceipts{h.store}).Invalidate(t.Context(), r.Number); err != nil {
			t.Fatal(err)
		}
	}
	invalidate()
	if result := importMail("again", domain.ChannelForwarded); result.Reread != 1 || channelOf() != domain.ChannelShopMail {
		t.Errorf("got %+v, %q", result, channelOf())
	}
	invalidate()
	h.pdfs[r.Number] = r.Number
	h.reader.receipts[r.Number] = from(r, domain.RetailerCarrefour, "")
	if ok, err := h.importer.reread(t.Context(), r.Number); err != nil || !ok || channelOf() != domain.ChannelShopMail {
		t.Errorf("got %v, %v, %q", ok, err, channelOf())
	}
	if got, _ := (fakeReceipts{h.store}).Get(t.Context(), r.Number); got.Retailer != domain.RetailerCarrefour {
		t.Errorf("the retailer is that of the new reading, got %q", got.Retailer)
	}
}

func TestAFailedMailTellsItsOrigin(t *testing.T) {
	h := newHouse(20)
	h.importer.reader = refusing{h.reader}
	result, err := h.importer.ImportMails(t.Context(), []domain.Mail{{MessageID: "m"}})
	if err != nil || result.Failed != 1 {
		t.Fatalf("got %+v, %v", result, err)
	}
	if trace := h.imports[0]; trace.Retailer != domain.RetailerCarrefour || trace.Channel != domain.ChannelForwarded {
		t.Errorf("got %+v", trace)
	}
}

// refusing recognises a receipt, but cannot read it.
type refusing struct{ domain.ReceiptReader }

func (refusing) Read(context.Context, domain.Mail) (domain.Receipt, domain.Sources, error) {
	return domain.Receipt{Retailer: domain.RetailerCarrefour, Channel: domain.ChannelForwarded}, domain.Sources{}, errors.New("unknown line")
}
