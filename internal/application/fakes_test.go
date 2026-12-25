package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// store is an in-memory fake of every storage port.
type store struct {
	receipts []domain.Receipt
	// archived holds what the archive knows of some receipts, by number.
	archived map[string]domain.ArchivedReceipt
	pdfs     map[string]string
	imports  []domain.MailImport
	items    []domain.Item
	products []domain.Product
	aisles   []domain.Aisle
	labels   map[string]string
	signals  []domain.Signal
	entries  []domain.ListEntry
	scans    []domain.ScanRun
	// lock guards scans: a collection runs beside the test.
	lock sync.Mutex
}

type (
	fakeReceipts struct{ *store }
	fakeImports  struct{ *store }
	fakeItems    struct{ *store }
	fakeLabels   struct{ *store }
	fakeProducts struct{ *store }
	fakeAisles   struct{ *store }
	fakeSignals  struct{ *store }
	fakeList     struct{ *store }
	fakeScans    struct{ *store }

	fakeArrangement struct{ *store }
)

func (f fakeArrangement) Clear(context.Context) error {
	f.items, f.products, f.aisles, f.signals, f.entries = nil, nil, nil, nil, nil
	clear(f.labels)
	return nil
}

func (f fakeReceipts) List(context.Context) ([]domain.Receipt, error) {
	var out []domain.Receipt
	for _, r := range f.receipts {
		if !f.archived[r.Number].Invalidated {
			out = append(out, r)
		}
	}
	return out, nil
}
func (f fakeReceipts) All(ctx context.Context) ([]domain.ArchivedReceipt, error) {
	var out []domain.ArchivedReceipt
	for _, r := range slices.Backward(f.receipts) {
		a, _ := f.Get(ctx, r.Number)
		out = append(out, a)
	}
	return out, nil
}
func (f fakeReceipts) Get(_ context.Context, number string) (domain.ArchivedReceipt, error) {
	for _, r := range f.receipts {
		if r.Number == number {
			a := f.archived[number]
			a.Receipt = r
			return a, nil
		}
	}
	return domain.ArchivedReceipt{}, domain.ErrNotFound
}
func (f fakeReceipts) PDF(_ context.Context, number string) ([]byte, error) {
	if pdf, ok := f.pdfs[number]; ok {
		return []byte(pdf), nil
	}
	return nil, domain.ErrNotFound
}
func (f fakeReceipts) Invalidate(ctx context.Context, number string) error {
	a, err := f.Get(ctx, number)
	a.Invalidated, a.Problem = true, ""
	f.archived[number] = a
	return err
}
func (f fakeReceipts) Refuse(ctx context.Context, number, reason string, version int, at time.Time) error {
	a, err := f.Get(ctx, number)
	a.Problem, a.ReaderVersion, a.ReadAt = reason, version, at
	f.archived[number] = a
	return err
}
func (f fakeReceipts) Replace(ctx context.Context, number string, reading domain.Reading) error {
	if _, err := f.Get(ctx, reading.Receipt.Number); err == nil && reading.Receipt.Number != number {
		return domain.ErrNumberTaken
	}
	f.store.receipts = slices.DeleteFunc(f.receipts, func(r domain.Receipt) bool { return r.Number == number })
	delete(f.archived, number)
	_, err := f.Save(ctx, reading)
	return err
}
func (f fakeReceipts) Save(_ context.Context, reading domain.Reading) (bool, error) {
	r := reading.Receipt
	f.pdfs[r.Number] = string(reading.Sources.PDF)
	if slices.ContainsFunc(f.receipts, func(o domain.Receipt) bool { return o.Number == r.Number }) {
		return false, nil
	}
	f.store.receipts = append(f.store.receipts, r)
	return true, nil
}

func (f fakeImports) List(context.Context) ([]domain.MailImport, error) { return f.imports, nil }
func (f fakeImports) Find(_ context.Context, id string) (domain.MailImport, error) {
	for _, t := range f.imports {
		if t.MessageID == id {
			return t, nil
		}
	}
	return domain.MailImport{}, domain.ErrNotFound
}
func (fakeImports) Source(context.Context, string, domain.SourceKind) ([]byte, error) {
	return nil, domain.ErrNotFound
}
func (f fakeImports) Record(_ context.Context, t domain.MailImport, _ domain.Sources) error {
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
func (f fakeLabels) AssignAll(ctx context.Context, placements []domain.Placement) error {
	for _, p := range placements {
		product := p.Product
		if i := slices.IndexFunc(f.products, func(o domain.Product) bool { return domain.SameName(o.Name, product.Name) }); i >= 0 {
			product = f.products[i]
		} else {
			if product.ItemID == "" {
				item, _ := itemNamed(ctx, fakeItems(f), p.Family)
				product.ItemID = item.ID
			}
			product, _ = fakeProducts(f).Save(ctx, product)
		}
		f.labels[p.Label] = product.ID
	}
	return nil
}
func (f fakeLabels) Forget(_ context.Context, r domain.Removal) error {
	for _, label := range r.Labels {
		delete(f.labels, label)
	}
	f.store.products = slices.DeleteFunc(f.products, func(p domain.Product) bool { return slices.Contains(r.ProductIDs, p.ID) })
	f.store.items = slices.DeleteFunc(f.items, func(i domain.Item) bool { return slices.Contains(r.ItemIDs, i.ID) })
	return nil
}

func (f fakeProducts) List(context.Context) ([]domain.Product, error) {
	return slices.Clone(f.products), nil
}
func (f fakeProducts) Save(_ context.Context, p domain.Product) (domain.Product, error) {
	if i := slices.IndexFunc(f.store.products, func(q domain.Product) bool { return q.ID == p.ID }); i >= 0 {
		f.store.products[i] = p
		return p, nil
	}
	p.ID = "product " + p.Name
	f.store.products = append(f.store.products, p)
	return p, nil
}

func (f fakeProducts) Move(ctx context.Context, m domain.ProductMove) (domain.Item, error) {
	family := m.Family
	if family.ID == "" {
		family, _ = fakeItems(f).Save(ctx, family)
	}
	for n := range f.products {
		if f.products[n].ID == m.Product.ID {
			f.products[n].ItemID = family.ID
		}
	}
	f.store.items = slices.DeleteFunc(f.items, func(i domain.Item) bool { return i.ID == m.Emptied })
	return family, nil
}

func (f fakeAisles) List(context.Context) ([]domain.Aisle, error) { return slices.Clone(f.aisles), nil }
func (f fakeAisles) Change(_ context.Context, c domain.AisleChange) error {
	into := c.Into
	if c.Save != nil {
		f.store.aisles = slices.Clone(c.Save)
		for n := range f.aisles {
			if f.aisles[n].ID == "" {
				f.aisles[n].ID = "aisle " + f.aisles[n].Name
				into = f.aisles[n].ID
			}
		}
	}
	for n := range f.items {
		if slices.Contains(c.ItemIDs, f.items[n].ID) {
			f.items[n].AisleID = into
		}
		for _, stock := range c.Stock {
			if slices.Contains(stock.ItemIDs, f.items[n].ID) {
				f.items[n].AisleID = f.aisles[slices.IndexFunc(f.aisles, func(a domain.Aisle) bool { return a.Name == stock.Aisle })].ID
			}
		}
	}
	f.store.aisles = slices.DeleteFunc(f.aisles, func(a domain.Aisle) bool { return a.ID == c.Delete })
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

func (f fakeScans) Save(_ context.Context, r domain.ScanRun) (domain.ScanRun, error) {
	f.lock.Lock()
	defer f.lock.Unlock()
	if r.ID == "" {
		r.ID = fmt.Sprintf("scan-%d", len(f.scans)+1)
		f.store.scans = append(f.store.scans, r)
		return r, nil
	}
	for n := range f.scans {
		if f.scans[n].ID == r.ID {
			f.scans[n] = r
		}
	}
	return r, nil
}
func (f fakeScans) Get(_ context.Context, id string) (domain.ScanRun, error) {
	f.lock.Lock()
	defer f.lock.Unlock()
	for _, r := range f.scans {
		if r.ID == id {
			return r, nil
		}
	}
	return domain.ScanRun{}, domain.ErrNotFound
}
func (f fakeScans) List(_ context.Context, limit int) ([]domain.ScanRun, error) {
	f.lock.Lock()
	defer f.lock.Unlock()
	out := slices.Clone(f.scans)
	slices.Reverse(out)
	return out[:min(limit, len(out))], nil
}
func (f fakeScans) Prune(_ context.Context, keep int) error {
	f.lock.Lock()
	defer f.lock.Unlock()
	f.store.scans = f.scans[max(0, len(f.scans)-keep):]
	return nil
}

// fakeReader reads mails and PDFs whose raw content is the number of a known receipt.
type fakeReader struct {
	version  int
	receipts map[string]domain.Receipt
	// failed holds what it recognises in some contents it cannot read.
	failed map[string]domain.Receipt
	// accepts is a reason a setting now accepts.
	accepts string
	// signed is a reason accepted on demand; asked notes the mails read that way.
	signed string
	asked  []string
}

func (f *fakeReader) Version() int { return f.version }
func (f *fakeReader) Reconsiders(reason string, withoutDMARC bool) bool {
	return f.accepts != "" && f.accepts == reason || withoutDMARC && f.signed == reason
}
func (f *fakeReader) Read(ctx context.Context, m domain.Mail) (domain.Receipt, domain.Sources, error) {
	if m.WithoutDMARC {
		f.asked = append(f.asked, m.MessageID)
	}
	return f.ReadPDF(ctx, m.Raw)
}
func (f *fakeReader) ReadPDF(_ context.Context, pdf []byte) (domain.Receipt, domain.Sources, error) {
	r, ok := f.receipts[string(pdf)]
	if !ok {
		return f.failed[string(pdf)], domain.Sources{PDF: pdf}, fmt.Errorf("cannot read %.20s", pdf)
	}
	return r, domain.Sources{PDF: pdf}, nil
}

type fakeMailbox struct {
	mails []domain.Mail
	read  []string
	// openErr refuses the sign-in; failAt fails the reading of this mail.
	openErr error
	failAt  string
	// gate, when set, holds each reading until it receives, or until ctx ends.
	gate chan struct{}
}

func (f *fakeMailbox) Open(context.Context) (domain.MailSession, error) { return f, f.openErr }
func (*fakeMailbox) Close() error                                       { return nil }
func (f *fakeMailbox) Search(context.Context) ([]domain.MailRef, error) {
	var refs []domain.MailRef
	for i, m := range f.mails {
		refs = append(refs, domain.MailRef{MessageID: m.MessageID, UID: uint32(i)})
	}
	return refs, nil
}
func (f *fakeMailbox) Read(ctx context.Context, ref domain.MailRef) (domain.Mail, bool, error) {
	if f.gate != nil {
		select {
		case <-f.gate:
		case <-ctx.Done():
			return domain.Mail{}, false, errors.New("connection closed")
		}
	}
	if ref.MessageID == f.failAt {
		return domain.Mail{}, false, errors.New("connection lost")
	}
	f.read = append(f.read, ref.MessageID)
	return f.mails[ref.UID], true, nil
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
	clock     *fakeClock
	reader    *fakeReader
	mailbox   *fakeMailbox
	importer  *ImportReceipts
	collect   *Collect
	pantry    *Pantry
	shopping  *Shopping
	sorting   *Sorting
	arranging *Arranging
	stocking  *Stocking
	insights  *Insights
}

// testNeeds is a small vocabulary: the real one is a file.
var testNeeds = domain.MergeNeeds([]domain.Need{need("lait", "lait"), need("beurre", "beurre"),
	need("roquette", "roq @legume"), need("roquefort", "roq @fromage"),
	need("steak haché", "sh @bouch")}, nil)

// testLayout is a small layout: the real one is a file.
var testLayout = func() domain.Layout {
	l, err := domain.NewLayout([]domain.LayoutAisle{
		{Name: "crèmerie", Column: 0, Needs: []string{"lait", "beurre"}, Departments: []string{"ultra frais"}},
		{Name: "fromages", Column: 0, Needs: []string{"roquefort"}, Departments: []string{"fromage"}},
		{Name: "boissons", Column: 2, Departments: []string{"eau", "vins"}},
	})
	if err != nil {
		panic(err)
	}
	return l
}()

func need(name string, terms ...string) domain.Need {
	n, err := domain.NewNeed(name, terms)
	if err != nil {
		panic(err)
	}
	return n
}

func newHouse(today int, receipts ...domain.Receipt) *house {
	s := &store{receipts: receipts, labels: map[string]string{},
		archived: map[string]domain.ArchivedReceipt{}, pdfs: map[string]string{}}
	h := &house{store: s, clock: &fakeClock{now: day(today).Add(time.Hour)},
		reader: &fakeReader{version: 1, receipts: map[string]domain.Receipt{}}, mailbox: &fakeMailbox{}}
	purchases := Purchases{Receipts: fakeReceipts{s}, Labels: fakeLabels{s}, Products: fakeProducts{s}}
	settle := NewSettleList(fakeList{s}, purchases)
	h.importer = NewImportReceipts(h.reader, fakeReceipts{s}, fakeReceipts{s}, fakeImports{s}, settle, h.clock)
	h.collect = NewCollect(h.mailbox, h.importer, fakeScans{s}, h.clock)
	h.pantry = NewPantry(purchases, fakeItems{s}, fakeAisles{s}, fakeSignals{s}, fakeList{s}, h.clock)
	h.shopping = NewShopping(purchases, fakeItems{s}, fakeList{s}, fakeSignals{s}, h.clock)
	h.sorting = NewSorting(purchases, fakeItems{s}, fakeSignals{s}, fakeList{s}, settle, testNeeds)
	h.arranging = NewArranging(fakeAisles{s}, fakeItems{s}, fakeProducts{s}, fakeArrangement{s}, h.sorting, settle)
	h.stocking = NewStocking(h.pantry, h.sorting, fakeAisles{s}, testLayout)
	h.insights = NewInsights(purchases, fakeItems{s}, fakeAisles{s}, fakeSignals{s}, fakeList{s}, h.clock)
	return h
}

func (h *house) mail(id string, r domain.Receipt) {
	h.mailbox.mails = append(h.mailbox.mails, domain.Mail{MessageID: id, Raw: []byte(r.Number)})
	h.reader.receipts[r.Number] = r
}
