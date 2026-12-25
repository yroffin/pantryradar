// Package pocketbase implements the storage ports with PocketBase collections.
package pocketbase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"

	"github.com/yroffin/placard/internal/domain"
)

// all returns every record of a collection. The data of one household stays small (a
// few thousand lines a year), so use cases work in memory.
func all(app core.App, collection, sort string) ([]*core.Record, error) {
	return app.FindRecordsByFilter(collection, "id != ''", sort, 0, 0)
}

// upsert finds the record whose field has this value, or makes a new one.
func upsert(app core.App, collection, field, value string) (*core.Record, error) {
	record, err := app.FindFirstRecordByData(collection, field, value)
	if err == nil {
		return record, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	c, err := app.FindCollectionByNameOrId(collection)
	if err != nil {
		return nil, err
	}
	record = core.NewRecord(c)
	record.Set(field, value)
	return record, nil
}

func at(record *core.Record, field string) time.Time { return record.GetDateTime(field).Time() }

// Receipts implements domain.Receipts and domain.ReceiptArchive.
type Receipts struct{ App core.App }

// Save writes the receipt and its lines in one transaction.
func (s Receipts) Save(_ context.Context, reading domain.Reading) (bool, error) {
	created := false
	err := s.App.RunInTransaction(func(tx core.App) error {
		record, err := upsert(tx, "receipt", "number", reading.Receipt.Number)
		if err != nil {
			return err
		}
		if !record.IsNew() {
			return nil
		}
		created = true
		return write(tx, record, reading)
	})
	return created && err == nil, err
}

// write fills the record of a receipt and adds its lines.
func write(tx core.App, record *core.Record, reading domain.Reading) error {
	receipt := reading.Receipt
	record.Set("number", receipt.Number)
	record.Set("purchased_at", receipt.PurchasedAt.UTC())
	record.Set("store", receipt.Store)
	record.Set("retailer", string(receipt.Retailer))
	record.Set("banner", string(receipt.Banner))
	record.Set("channel", string(receipt.Channel))
	record.Set("total_cents", receipt.TotalCents)
	record.Set("text", reading.Sources.Text)
	record.Set("reader_version", reading.ReaderVersion)
	if !reading.At.IsZero() {
		record.Set("read_at", reading.At.UTC())
	}
	if err := attach(record, "pdf", reading.Sources.PDF, receipt.Number+".pdf"); err != nil {
		return err
	}
	if err := tx.Save(record); err != nil {
		return err
	}
	lines, err := tx.FindCollectionByNameOrId("receipt_line")
	if err != nil {
		return err
	}
	for i, l := range receipt.Lines {
		line := core.NewRecord(lines)
		line.Set("receipt", record.Id)
		line.Set("position", i+1)
		line.Set("department", l.Department)
		line.Set("label", l.Label)
		line.Set("amount_cents", l.AmountCents)
		line.Set("quantity", l.Quantity)
		line.Set("weight_grams", l.WeightGrams)
		if err := tx.Save(line); err != nil {
			return fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	return nil
}

// attach sets a file field. Nothing to attach leaves the file already there.
func attach(record *core.Record, field string, content []byte, name string) error {
	if len(content) == 0 {
		return nil
	}
	file, err := filesystem.NewFileFromBytes(content, name)
	if err != nil {
		return err
	}
	record.Set(field, file)
	return nil
}

// stored reads a file of a record.
func stored(app core.App, record *core.Record, field string) ([]byte, error) {
	name := record.GetString(field)
	if name == "" {
		return nil, domain.ErrNotFound
	}
	files, err := app.NewFilesystem()
	if err != nil {
		return nil, err
	}
	defer func() { _ = files.Close() }()
	reader, err := files.GetReader(record.BaseFilesPath() + "/" + name)
	if errors.Is(err, filesystem.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = reader.Close() }()
	return io.ReadAll(reader)
}

// List returns the receipts that count, oldest first.
func (s Receipts) List(ctx context.Context) ([]domain.Receipt, error) {
	archived, err := s.All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Receipt, 0, len(archived))
	for _, r := range slices.Backward(archived) {
		if !r.Invalidated {
			out = append(out, r.Receipt)
		}
	}
	return out, nil
}

// All returns every receipt, newest first.
func (s Receipts) All(context.Context) ([]domain.ArchivedReceipt, error) {
	records, err := all(s.App, "receipt", "-purchased_at")
	if err != nil {
		return nil, err
	}
	lines, err := all(s.App, "receipt_line", "position")
	if err != nil {
		return nil, err
	}
	byReceipt := map[string][]domain.Line{}
	for _, l := range lines {
		id := l.GetString("receipt")
		byReceipt[id] = append(byReceipt[id], toLine(l))
	}
	out := make([]domain.ArchivedReceipt, 0, len(records))
	for _, r := range records {
		out = append(out, toArchived(r, byReceipt[r.Id]))
	}
	return out, nil
}

// Get returns one receipt.
func (s Receipts) Get(_ context.Context, number string) (domain.ArchivedReceipt, error) {
	record, err := s.App.FindFirstRecordByData("receipt", "number", number)
	if err != nil {
		return domain.ArchivedReceipt{}, notFound(err)
	}
	records, err := linesOf(s.App, record)
	if err != nil {
		return domain.ArchivedReceipt{}, err
	}
	var lines []domain.Line
	for _, l := range records {
		lines = append(lines, toLine(l))
	}
	return toArchived(record, lines), nil
}

func linesOf(app core.App, receipt *core.Record) ([]*core.Record, error) {
	return app.FindRecordsByFilter("receipt_line", "receipt = {:id}", "position", 0, 0, dbx.Params{"id": receipt.Id})
}

func toLine(l *core.Record) domain.Line {
	return domain.Line{
		Department:  l.GetString("department"),
		Label:       l.GetString("label"),
		AmountCents: l.GetInt("amount_cents"),
		Quantity:    l.GetInt("quantity"),
		WeightGrams: l.GetInt("weight_grams"),
	}
}

func toArchived(r *core.Record, lines []domain.Line) domain.ArchivedReceipt {
	return domain.ArchivedReceipt{
		Receipt: domain.Receipt{
			Number:      r.GetString("number"),
			PurchasedAt: at(r, "purchased_at"),
			Store:       r.GetString("store"),
			Retailer:    domain.Retailer(r.GetString("retailer")),
			Banner:      domain.Banner(r.GetString("banner")),
			Channel:     domain.Channel(r.GetString("channel")),
			TotalCents:  r.GetInt("total_cents"),
			Lines:       lines,
		},
		Invalidated:   r.GetBool("invalidated"),
		Problem:       r.GetString("problem"),
		Text:          r.GetString("text"),
		HasPDF:        r.GetString("pdf") != "",
		ReaderVersion: r.GetInt("reader_version"),
		ReadAt:        at(r, "read_at"),
	}
}

// PDF returns the original file of a receipt.
func (s Receipts) PDF(_ context.Context, number string) ([]byte, error) {
	record, err := s.App.FindFirstRecordByData("receipt", "number", number)
	if err != nil {
		return nil, notFound(err)
	}
	return stored(s.App, record, "pdf")
}

// Invalidate sets the receipt aside.
func (s Receipts) Invalidate(_ context.Context, number string) error {
	record, err := s.App.FindFirstRecordByData("receipt", "number", number)
	if err != nil {
		return notFound(err)
	}
	record.Set("invalidated", true)
	record.Set("problem", "")
	return s.App.Save(record)
}

// Replace writes a new reading over the receipt, in one transaction. Its mails follow it
// when its number changes.
func (s Receipts) Replace(_ context.Context, number string, reading domain.Reading) error {
	return s.App.RunInTransaction(func(tx core.App) error {
		record, err := tx.FindFirstRecordByData("receipt", "number", number)
		if err != nil {
			return notFound(err)
		}
		if renamed := reading.Receipt.Number; renamed != number {
			_, err := tx.FindFirstRecordByData("receipt", "number", renamed)
			if err == nil {
				return domain.ErrNumberTaken
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			mails, err := tx.FindRecordsByFilter("mail_import", "receipt_number = {:number}", "", 0, 0, dbx.Params{"number": number})
			if err != nil {
				return err
			}
			for _, m := range mails {
				m.Set("receipt_number", renamed)
				if err := tx.Save(m); err != nil {
					return err
				}
			}
		}
		old, err := linesOf(tx, record)
		if err != nil {
			return err
		}
		for _, l := range old {
			if err := tx.Delete(l); err != nil {
				return err
			}
		}
		record.Set("invalidated", false)
		record.Set("problem", "")
		return write(tx, record, reading)
	})
}

// Refuse notes why a new reading failed.
func (s Receipts) Refuse(_ context.Context, number, reason string, readerVersion int, when time.Time) error {
	record, err := s.App.FindFirstRecordByData("receipt", "number", number)
	if err != nil {
		return notFound(err)
	}
	record.Set("problem", reason)
	record.Set("reader_version", readerVersion)
	record.Set("read_at", when.UTC())
	return s.App.Save(record)
}

// Imports implements domain.Imports.
type Imports struct{ App core.App }

// List returns the trace of every mail read.
func (s Imports) List(context.Context) ([]domain.MailImport, error) {
	records, err := all(s.App, "mail_import", "at")
	if err != nil {
		return nil, err
	}
	out := make([]domain.MailImport, 0, len(records))
	for _, r := range records {
		out = append(out, toMailImport(r))
	}
	return out, nil
}

// Find returns the trace of one mail.
func (s Imports) Find(_ context.Context, messageID string) (domain.MailImport, error) {
	record, err := s.App.FindFirstRecordByData("mail_import", "message_id", messageID)
	if err != nil {
		return domain.MailImport{}, notFound(err)
	}
	return toMailImport(record), nil
}

func toMailImport(r *core.Record) domain.MailImport {
	trace := domain.MailImport{
		ID:            r.Id,
		MessageID:     r.GetString("message_id"),
		Status:        domain.ImportStatus(r.GetString("status")),
		Error:         r.GetString("error"),
		ReceiptNumber: r.GetString("receipt_number"),
		Retailer:      domain.Retailer(r.GetString("retailer")),
		Banner:        domain.Banner(r.GetString("banner")),
		Channel:       domain.Channel(r.GetString("channel")),
		ReaderVersion: r.GetInt("reader_version"),
		At:            at(r, "at"),
		Subject:       r.GetString("subject"),
		SentAt:        at(r, "sent_at"),
	}
	// The fields have the names of the sources.
	for _, kind := range []domain.SourceKind{domain.SourcePDF, domain.SourceText, domain.SourceMail} {
		if r.GetString(string(kind)) != "" {
			trace.Kept = append(trace.Kept, kind)
		}
	}
	return trace
}

// Record writes the trace of a mail and its sources, replacing an older one.
func (s Imports) Record(_ context.Context, trace domain.MailImport, sources domain.Sources) error {
	record, err := upsert(s.App, "mail_import", "message_id", trace.MessageID)
	if err != nil {
		return err
	}
	record.Set("status", string(trace.Status))
	record.Set("error", trace.Error)
	record.Set("receipt_number", trace.ReceiptNumber)
	record.Set("retailer", string(trace.Retailer))
	record.Set("banner", string(trace.Banner))
	record.Set("channel", string(trace.Channel))
	record.Set("reader_version", trace.ReaderVersion)
	record.Set("at", trace.At.UTC())
	if sources.Text != "" {
		record.Set("text", sources.Text)
	}
	if sources.Subject != "" {
		record.Set("subject", sources.Subject)
	}
	if !sources.SentAt.IsZero() {
		record.Set("sent_at", sources.SentAt.UTC())
	}
	if err := attach(record, "pdf", sources.PDF, "receipt.pdf"); err != nil {
		return err
	}
	if err := attach(record, "mail", sources.Mail, "mail.eml"); err != nil {
		return err
	}
	return s.App.Save(record)
}

// Source returns something the mail held.
func (s Imports) Source(_ context.Context, id string, kind domain.SourceKind) ([]byte, error) {
	record, err := s.App.FindRecordById("mail_import", id)
	if err != nil {
		return nil, notFound(err)
	}
	switch kind {
	case domain.SourcePDF, domain.SourceMail:
		return stored(s.App, record, string(kind))
	case domain.SourceText:
		if text := record.GetString("text"); text != "" {
			return []byte(text), nil
		}
	}
	return nil, domain.ErrNotFound
}

// Scans implements domain.Scans.
type Scans struct{ App core.App }

// stepRecord is a step as stored.
type stepRecord struct {
	State string `json:"state"`
	Ms    int64  `json:"ms"`
}

// shopRecord is a shop as stored.
type shopRecord struct {
	Retailer domain.Retailer `json:"retailer"`
	Banner   domain.Banner   `json:"banner"`
}

// newestFirst breaks a tie of dates by the order of creation.
const newestFirst = "-started_at,-@rowid"

// Save writes the collection.
func (s Scans) Save(_ context.Context, run domain.ScanRun) (domain.ScanRun, error) {
	var record *core.Record
	if run.ID == "" {
		c, err := s.App.FindCollectionByNameOrId("scan_run")
		if err != nil {
			return run, err
		}
		record = core.NewRecord(c)
	} else {
		var err error
		if record, err = s.App.FindRecordById("scan_run", run.ID); err != nil {
			return run, notFound(err)
		}
	}
	steps := make([]stepRecord, 0, len(run.Steps))
	for _, p := range run.Steps {
		steps = append(steps, stepRecord{State: string(p.State), Ms: p.Duration.Milliseconds()})
	}
	shops := make([]shopRecord, 0, len(run.Shops))
	for _, s := range run.Shops {
		shops = append(shops, shopRecord(s))
	}
	record.Set("shops", shops)
	record.Set("origin", string(run.Origin))
	record.Set("status", string(run.Status))
	record.Set("started_at", run.StartedAt.UTC())
	if !run.EndedAt.IsZero() {
		record.Set("ended_at", run.EndedAt.UTC())
	}
	record.Set("error", run.Error)
	record.Set("steps", steps)
	record.Set("found", run.Counts.Found)
	record.Set("new", run.Counts.New)
	record.Set("read", run.Counts.Read)
	record.Set("unreadable", run.Counts.Unreadable)
	record.Set("imported", run.Counts.Imported)
	record.Set("known", run.Counts.Known)
	record.Set("removed", run.Counts.Removed)
	record.Set("reread", run.Counts.Reread)
	record.Set("still_invalid", run.Counts.StillInvalid)
	if err := s.App.Save(record); err != nil {
		return run, err
	}
	run.ID = record.Id
	return run, nil
}

// Get returns one collection.
func (s Scans) Get(_ context.Context, id string) (domain.ScanRun, error) {
	record, err := s.App.FindRecordById("scan_run", id)
	if err != nil {
		return domain.ScanRun{}, notFound(err)
	}
	return toScanRun(record)
}

// List returns the last collections, newest first.
func (s Scans) List(_ context.Context, limit int) ([]domain.ScanRun, error) {
	records, err := s.App.FindRecordsByFilter("scan_run", "id != ''", newestFirst, limit, 0)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ScanRun, 0, len(records))
	for _, r := range records {
		run, err := toScanRun(r)
		if err != nil {
			return nil, err
		}
		out = append(out, run)
	}
	return out, nil
}

// Prune deletes all but the last collections.
func (s Scans) Prune(_ context.Context, keep int) error {
	records, err := all(s.App, "scan_run", newestFirst)
	if err != nil {
		return err
	}
	for _, r := range records[min(keep, len(records)):] {
		if err := s.App.Delete(r); err != nil {
			return err
		}
	}
	return nil
}

func toScanRun(r *core.Record) (domain.ScanRun, error) {
	run := domain.ScanRun{
		ID: r.Id, Origin: domain.ScanOrigin(r.GetString("origin")), Status: domain.ScanStatus(r.GetString("status")),
		StartedAt: at(r, "started_at"), EndedAt: at(r, "ended_at"), Error: r.GetString("error"),
		Counts: domain.ScanCounts{Found: r.GetInt("found"), New: r.GetInt("new"), Read: r.GetInt("read"),
			Unreadable: r.GetInt("unreadable"), Imported: r.GetInt("imported"), Known: r.GetInt("known"), Removed: r.GetInt("removed"),
			Reread: r.GetInt("reread"), StillInvalid: r.GetInt("still_invalid")},
	}
	var steps []stepRecord
	if err := r.UnmarshalJSONField("steps", &steps); err != nil {
		return run, fmt.Errorf("steps of the collection %s: %w", r.Id, err)
	}
	for i := range min(len(steps), len(run.Steps)) {
		run.Steps[i] = domain.StepProgress{State: domain.StepState(steps[i].State),
			Duration: time.Duration(steps[i].Ms) * time.Millisecond}
	}
	var shops []shopRecord
	if err := r.UnmarshalJSONField("shops", &shops); err != nil {
		return run, fmt.Errorf("shops of the collection %s: %w", r.Id, err)
	}
	for _, s := range shops {
		run.Shops = append(run.Shops, domain.Shop(s))
	}
	return run, nil
}

func notFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}

// Items implements domain.Items.
type Items struct{ App core.App }

// List returns every item, by name.
func (s Items) List(context.Context) ([]domain.Item, error) {
	records, err := all(s.App, "item", "name")
	if err != nil {
		return nil, err
	}
	out := make([]domain.Item, 0, len(records))
	for _, r := range records {
		out = append(out, domain.Item{ID: r.Id, Name: r.GetString("name"),
			Kind: domain.Kind(r.GetString("kind")), ManualDays: r.GetInt("manual_days"), AisleID: r.GetString("aisle")})
	}
	return out, nil
}

// Save creates or updates an item.
func (s Items) Save(_ context.Context, item domain.Item) (domain.Item, error) {
	var record *core.Record
	if item.ID == "" {
		c, err := s.App.FindCollectionByNameOrId("item")
		if err != nil {
			return item, err
		}
		record = core.NewRecord(c)
	} else {
		found, err := s.App.FindRecordById("item", item.ID)
		if errors.Is(err, sql.ErrNoRows) {
			return item, domain.ErrNotFound
		}
		if err != nil {
			return item, err
		}
		record = found
	}
	// Two items with one name would split the purchases of a product.
	twins, err := s.List(context.Background())
	if err != nil {
		return item, err
	}
	for _, twin := range twins {
		if twin.ID != item.ID && domain.SameName(twin.Name, item.Name) {
			return item, domain.Invalid("another item has this name")
		}
	}
	record.Set("name", item.Name)
	record.Set("kind", string(item.Kind))
	record.Set("manual_days", item.ManualDays)
	record.Set("aisle", item.AisleID)
	if err := s.App.Save(record); err != nil {
		return item, err
	}
	item.ID = record.Id
	return item, nil
}

// Products implements domain.Products.
type Products struct{ App core.App }

// List returns every product, by name.
func (s Products) List(context.Context) ([]domain.Product, error) {
	records, err := all(s.App, "product", "name")
	if err != nil {
		return nil, err
	}
	out := make([]domain.Product, 0, len(records))
	for _, r := range records {
		out = append(out, domain.Product{ID: r.Id, Name: r.GetString("name"), ItemID: r.GetString("item")})
	}
	return out, nil
}

// Save creates or updates a product.
func (s Products) Save(ctx context.Context, product domain.Product) (domain.Product, error) {
	twins, err := s.List(ctx)
	if err != nil {
		return product, err
	}
	for _, twin := range twins {
		if twin.ID != product.ID && domain.SameName(twin.Name, product.Name) {
			return product, domain.Invalid("another product has this name")
		}
	}
	var record *core.Record
	if product.ID == "" {
		c, err := s.App.FindCollectionByNameOrId("product")
		if err != nil {
			return product, err
		}
		record = core.NewRecord(c)
	} else if record, err = s.App.FindRecordById("product", product.ID); err != nil {
		return product, notFound(err)
	}
	record.Set("name", product.Name)
	record.Set("item", product.ItemID)
	if err := s.App.Save(record); err != nil {
		return product, err
	}
	product.ID = record.Id
	return product, nil
}

// Move writes the family when it is new, then the product, and deletes the family left empty.
func (s Products) Move(ctx context.Context, move domain.ProductMove) (domain.Item, error) {
	family := move.Family
	err := s.App.RunInTransaction(func(tx core.App) error {
		if family.ID == "" {
			var err error
			if family, err = (Items{App: tx}).Save(ctx, family); err != nil {
				return err
			}
		}
		move.Product.ItemID = family.ID
		if _, err := (Products{App: tx}).Save(ctx, move.Product); err != nil {
			return err
		}
		if move.Emptied == "" {
			return nil
		}
		record, err := tx.FindRecordById("item", move.Emptied)
		if err != nil {
			return notFound(err)
		}
		return tx.Delete(record)
	})
	return family, err
}

// Aisles implements domain.Aisles.
type Aisles struct{ App core.App }

// List returns every aisle, by column then rank.
func (s Aisles) List(context.Context) ([]domain.Aisle, error) {
	records, err := all(s.App, "aisle", "map_column,map_rank,name")
	if err != nil {
		return nil, err
	}
	out := make([]domain.Aisle, 0, len(records))
	for _, r := range records {
		out = append(out, domain.Aisle{ID: r.Id, Name: r.GetString("name"), Column: r.GetInt("map_column"), Rank: r.GetInt("map_rank")})
	}
	return out, nil
}

// Change writes a change of the map in one transaction.
func (s Aisles) Change(_ context.Context, change domain.AisleChange) error {
	return s.App.RunInTransaction(func(tx core.App) error {
		c, err := tx.FindCollectionByNameOrId("aisle")
		if err != nil {
			return err
		}
		into, named := change.Into, map[string]string{}
		for _, a := range change.Save {
			record := core.NewRecord(c)
			if a.ID != "" {
				if record, err = tx.FindRecordById("aisle", a.ID); err != nil {
					return notFound(err)
				}
			}
			record.Set("name", a.Name)
			record.Set("map_column", a.Column)
			record.Set("map_rank", a.Rank)
			if err := tx.Save(record); err != nil {
				return err
			}
			if a.ID == "" {
				into = record.Id
			}
			named[a.Name] = record.Id
		}
		if err := placeItems(tx, change.ItemIDs, into); err != nil {
			return err
		}
		for _, stock := range change.Stock {
			aisleID, known := named[stock.Aisle]
			if !known {
				return domain.ErrNotFound
			}
			if err := placeItems(tx, stock.ItemIDs, aisleID); err != nil {
				return err
			}
		}
		if change.Delete == "" {
			return nil
		}
		record, err := tx.FindRecordById("aisle", change.Delete)
		if err != nil {
			return notFound(err)
		}
		return tx.Delete(record)
	})
}

func placeItems(tx core.App, itemIDs []string, aisleID string) error {
	for _, id := range itemIDs {
		record, err := tx.FindRecordById("item", id)
		if err != nil {
			return notFound(err)
		}
		record.Set("aisle", aisleID)
		if err := tx.Save(record); err != nil {
			return err
		}
	}
	return nil
}

// Arrangement implements domain.Arrangement.
type Arrangement struct{ App core.App }

// Clear deletes every record made by sorting and arranging, in one transaction.
func (s Arrangement) Clear(context.Context) error {
	return s.App.RunInTransaction(func(tx core.App) error {
		// What points to a record goes before it.
		for _, collection := range []string{"list_entry", "stock_signal", "label", "product", "item", "aisle"} {
			records, err := all(tx, collection, "")
			if err != nil {
				return err
			}
			for _, r := range records {
				if err := tx.Delete(r); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Labels implements domain.Labels.
type Labels struct{ App core.App }

// List returns the product of each sorted label.
func (s Labels) List(context.Context) (map[string]string, error) {
	records, err := all(s.App, "label", "text")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(records))
	for _, r := range records {
		out[r.GetString("text")] = r.GetString("product")
	}
	return out, nil
}

// Assign links a label to a product; an empty product ignores the label.
func (s Labels) Assign(_ context.Context, label, productID string) error {
	record, err := upsert(s.App, "label", "text", label)
	if err != nil {
		return err
	}
	record.Set("product", productID)
	return s.App.Save(record)
}

// AssignAll writes a batch in one transaction.
func (s Labels) AssignAll(ctx context.Context, placements []domain.Placement) error {
	return s.App.RunInTransaction(func(tx core.App) error {
		c, err := tx.FindCollectionByNameOrId("label")
		if err != nil {
			return err
		}
		families, products := map[string]string{}, map[string]string{} // created here, by name
		for _, p := range placements {
			product, name := p.Product, domain.Fold(p.Product.Name)
			if product.ID == "" {
				product.ID = products[name]
			}
			if product.ID == "" {
				family := domain.Fold(p.Family)
				if product.ItemID == "" {
					product.ItemID = families[family]
				}
				if product.ItemID == "" {
					item, err := (Items{App: tx}).Save(ctx, domain.Item{Name: p.Family, Kind: domain.KindCyclic})
					if err != nil {
						return err
					}
					product.ItemID, families[family] = item.ID, item.ID
				}
				if product, err = (Products{App: tx}).Save(ctx, product); err != nil {
					return err
				}
				products[name] = product.ID
			}
			// Always a new record: a label sorted meanwhile is refused by its unique index.
			record := core.NewRecord(c)
			record.Set("text", p.Label)
			record.Set("product", product.ID)
			if err := tx.Save(record); err != nil {
				return err
			}
		}
		return nil
	})
}

// Forget deletes links, products and items in one transaction. What is already gone is fine.
func (s Labels) Forget(_ context.Context, removal domain.Removal) error {
	return s.App.RunInTransaction(func(tx core.App) error {
		for _, r := range []struct {
			collection, field string
			values            []string
		}{{"label", "text", removal.Labels}, {"product", "id", removal.ProductIDs}, {"item", "id", removal.ItemIDs}} {
			for _, value := range r.values {
				record, err := tx.FindFirstRecordByData(r.collection, r.field, value)
				if errors.Is(err, sql.ErrNoRows) {
					continue
				}
				if err != nil {
					return err
				}
				if err := tx.Delete(record); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Signals implements domain.Signals.
type Signals struct{ App core.App }

// List returns every signal, oldest first.
func (s Signals) List(context.Context) ([]domain.Signal, error) {
	records, err := all(s.App, "stock_signal", "at")
	if err != nil {
		return nil, err
	}
	out := make([]domain.Signal, 0, len(records))
	for _, r := range records {
		out = append(out, domain.Signal{ItemID: r.GetString("item"),
			Kind: domain.SignalKind(r.GetString("kind")), At: at(r, "at")})
	}
	return out, nil
}

// Add writes a signal.
func (s Signals) Add(_ context.Context, signal domain.Signal) error {
	c, err := s.App.FindCollectionByNameOrId("stock_signal")
	if err != nil {
		return err
	}
	record := core.NewRecord(c)
	record.Set("item", signal.ItemID)
	record.Set("kind", string(signal.Kind))
	record.Set("at", signal.At.UTC())
	return s.App.Save(record)
}

// ShoppingList implements domain.ShoppingList.
type ShoppingList struct{ App core.App }

// List returns the entries, oldest first.
func (s ShoppingList) List(context.Context) ([]domain.ListEntry, error) {
	records, err := all(s.App, "list_entry", "added_at")
	if err != nil {
		return nil, err
	}
	out := make([]domain.ListEntry, 0, len(records))
	for _, r := range records {
		out = append(out, domain.ListEntry{ItemID: r.GetString("item"), ProductID: r.GetString("product"), AddedAt: at(r, "added_at"), Done: r.GetBool("done")})
	}
	return out, nil
}

// Put creates or replaces the entry of an item.
func (s ShoppingList) Put(_ context.Context, entry domain.ListEntry) error {
	record, err := upsert(s.App, "list_entry", "item", entry.ItemID)
	if err != nil {
		return err
	}
	record.Set("product", entry.ProductID)
	record.Set("added_at", entry.AddedAt.UTC())
	record.Set("done", entry.Done)
	return s.App.Save(record)
}

// Remove deletes the entry of an item, if any.
func (s ShoppingList) Remove(_ context.Context, itemID string) error {
	record, err := s.App.FindFirstRecordByData("list_entry", "item", itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.App.Delete(record)
}
