package application

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// store is an in-memory fake of every storage port.
type store struct {
	receipts []domain.Receipt
	imports  []domain.MailImport
	items    []domain.Item
	labels   map[string]string
	signals  []domain.Signal
	entries  []domain.ListEntry
}

type (
	fakeReceipts struct{ *store }
	fakeImports  struct{ *store }
	fakeItems    struct{ *store }
	fakeLabels   struct{ *store }
	fakeSignals  struct{ *store }
	fakeList     struct{ *store }
)

func (f fakeReceipts) List(context.Context) ([]domain.Receipt, error) { return f.receipts, nil }
func (f fakeReceipts) Save(_ context.Context, r domain.Receipt, _ []byte) (bool, error) {
	if slices.ContainsFunc(f.receipts, func(o domain.Receipt) bool { return o.Number == r.Number }) {
		return false, nil
	}
	f.store.receipts = append(f.store.receipts, r)
	return true, nil
}

func (f fakeImports) List(context.Context) ([]domain.MailImport, error) { return f.imports, nil }
func (f fakeImports) Record(_ context.Context, t domain.MailImport) error {
	f.store.imports = slices.DeleteFunc(f.imports, func(o domain.MailImport) bool { return o.MessageID == t.MessageID })
	f.store.imports = append(f.store.imports, t)
	return nil
}

func (f fakeItems) List(context.Context) ([]domain.Item, error) { return f.items, nil }
func (f fakeItems) Save(_ context.Context, i domain.Item) (domain.Item, error) {
	if i.ID == "" {
		i.ID = fmt.Sprintf("item-%d", len(f.items)+1)
		f.store.items = append(f.store.items, i)
		return i, nil
	}
	for n := range f.items {
		if f.items[n].ID == i.ID {
			f.items[n] = i
		}
	}
	return i, nil
}

func (f fakeLabels) List(context.Context) (map[string]string, error) { return f.labels, nil }
func (f fakeLabels) Assign(_ context.Context, label, id string) error {
	f.labels[label] = id
	return nil
}

func (f fakeSignals) List(context.Context) ([]domain.Signal, error) { return f.signals, nil }
func (f fakeSignals) Add(_ context.Context, s domain.Signal) error {
	f.store.signals = append(f.store.signals, s)
	return nil
}

func (f fakeList) List(context.Context) ([]domain.ListEntry, error) {
	return slices.Clone(f.entries), nil
}
func (f fakeList) Put(ctx context.Context, e domain.ListEntry) error {
	_ = f.Remove(ctx, e.ItemID)
	f.store.entries = append(f.store.entries, e)
	return nil
}
func (f fakeList) Remove(_ context.Context, id string) error {
	f.store.entries = slices.DeleteFunc(slices.Clone(f.entries), func(e domain.ListEntry) bool { return e.ItemID == id })
	return nil
}

// fakeReader reads mails whose raw content is the number of a known receipt.
type fakeReader struct {
	version  int
	receipts map[string]domain.Receipt
}

func (f *fakeReader) Version() int { return f.version }
func (f *fakeReader) Read(_ context.Context, m domain.Mail) (domain.Receipt, []byte, error) {
	r, ok := f.receipts[string(m.Raw)]
	if !ok {
		return r, nil, fmt.Errorf("cannot read %s", m.MessageID)
	}
	return r, []byte("pdf"), nil
}

type fakeMailbox struct {
	mails []domain.Mail
	read  []string
}

func (f *fakeMailbox) Each(_ context.Context, skip func(string) bool, handle func(domain.Mail) error) error {
	for _, m := range f.mails {
		if skip(m.MessageID) {
			continue
		}
		f.read = append(f.read, m.MessageID)
		if err := handle(m); err != nil {
			return err
		}
	}
	return nil
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time         { return c.now }
func (*fakeClock) Location() *time.Location { return time.UTC }

func day(n int) time.Time { return time.Date(2026, 1, 1, 18, 0, 0, 0, time.UTC).AddDate(0, 0, n) }

func receipt(n int, labels ...string) domain.Receipt {
	r := domain.Receipt{Number: fmt.Sprintf("r-%d", n), PurchasedAt: day(n)}
	for _, l := range labels {
		r.Lines = append(r.Lines, domain.Line{Department: "FRAIS", Label: l, AmountCents: 200 + n, Quantity: 1})
		r.TotalCents += 200 + n
	}
	return r
}

type house struct {
	*store
	clock    *fakeClock
	reader   *fakeReader
	mailbox  *fakeMailbox
	importer *ImportReceipts
	pantry   *Pantry
	shopping *Shopping
	sorting  *Sorting
	insights *Insights
}

func newHouse(today int, receipts ...domain.Receipt) *house {
	s := &store{receipts: receipts, labels: map[string]string{}}
	h := &house{store: s, clock: &fakeClock{now: day(today).Add(time.Hour)},
		reader: &fakeReader{version: 1, receipts: map[string]domain.Receipt{}}, mailbox: &fakeMailbox{}}
	settle := NewSettleList(fakeList{s}, fakeReceipts{s}, fakeLabels{s})
	h.importer = NewImportReceipts(h.mailbox, h.reader, fakeReceipts{s}, fakeImports{s}, settle, h.clock)
	h.pantry = NewPantry(fakeReceipts{s}, fakeItems{s}, fakeLabels{s}, fakeSignals{s}, fakeList{s}, h.clock)
	h.shopping = NewShopping(fakeItems{s}, fakeList{s}, fakeSignals{s}, h.clock)
	h.sorting = NewSorting(fakeReceipts{s}, fakeItems{s}, fakeLabels{s}, settle)
	h.insights = NewInsights(fakeReceipts{s}, fakeItems{s}, fakeLabels{s}, fakeSignals{s}, h.clock)
	return h
}

func (h *house) mail(id string, r domain.Receipt) {
	h.mailbox.mails = append(h.mailbox.mails, domain.Mail{MessageID: id, Raw: []byte(r.Number)})
	h.reader.receipts[r.Number] = r
}
