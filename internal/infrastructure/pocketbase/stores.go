// Package pocketbase implements the storage ports with PocketBase collections.
package pocketbase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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

// Receipts implements domain.Receipts.
type Receipts struct{ App core.App }

// Save writes the receipt and its lines in one transaction.
func (s Receipts) Save(_ context.Context, receipt domain.Receipt, pdf []byte) (bool, error) {
	created := false
	err := s.App.RunInTransaction(func(tx core.App) error {
		record, err := upsert(tx, "receipt", "number", receipt.Number)
		if err != nil {
			return err
		}
		if !record.IsNew() {
			return nil
		}
		record.Set("purchased_at", receipt.PurchasedAt.UTC())
		record.Set("store", receipt.Store)
		record.Set("total_cents", receipt.TotalCents)
		if len(pdf) > 0 {
			file, err := filesystem.NewFileFromBytes(pdf, receipt.Number+".pdf")
			if err != nil {
				return err
			}
			record.Set("pdf", file)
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
		created = true
		return nil
	})
	return created && err == nil, err
}

// List returns every receipt, oldest first.
func (s Receipts) List(context.Context) ([]domain.Receipt, error) {
	records, err := all(s.App, "receipt", "purchased_at")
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
		byReceipt[id] = append(byReceipt[id], domain.Line{
			Department:  l.GetString("department"),
			Label:       l.GetString("label"),
			AmountCents: l.GetInt("amount_cents"),
			Quantity:    l.GetInt("quantity"),
			WeightGrams: l.GetInt("weight_grams"),
		})
	}
	out := make([]domain.Receipt, 0, len(records))
	for _, r := range records {
		out = append(out, domain.Receipt{
			Number:      r.GetString("number"),
			PurchasedAt: at(r, "purchased_at"),
			Store:       r.GetString("store"),
			TotalCents:  r.GetInt("total_cents"),
			Lines:       byReceipt[r.Id],
		})
	}
	return out, nil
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
		out = append(out, domain.MailImport{
			MessageID:     r.GetString("message_id"),
			Status:        domain.ImportStatus(r.GetString("status")),
			Error:         r.GetString("error"),
			ReceiptNumber: r.GetString("receipt_number"),
			ReaderVersion: r.GetInt("reader_version"),
			At:            at(r, "at"),
		})
	}
	return out, nil
}

// Record writes the trace of a mail, replacing an older one.
func (s Imports) Record(_ context.Context, trace domain.MailImport) error {
	record, err := upsert(s.App, "mail_import", "message_id", trace.MessageID)
	if err != nil {
		return err
	}
	record.Set("status", string(trace.Status))
	record.Set("error", trace.Error)
	record.Set("receipt_number", trace.ReceiptNumber)
	record.Set("reader_version", trace.ReaderVersion)
	record.Set("at", trace.At.UTC())
	return s.App.Save(record)
}

// Scans implements domain.Scans.
type Scans struct{ App core.App }

// stepRecord is a step as stored.
type stepRecord struct {
	State string `json:"state"`
	Ms    int64  `json:"ms"`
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
			Unreadable: r.GetInt("unreadable"), Imported: r.GetInt("imported"), Known: r.GetInt("known"), Removed: r.GetInt("removed")},
	}
	var steps []stepRecord
	if err := r.UnmarshalJSONField("steps", &steps); err != nil {
		return run, fmt.Errorf("steps of the collection %s: %w", r.Id, err)
	}
	for i := range min(len(steps), len(run.Steps)) {
		run.Steps[i] = domain.StepProgress{State: domain.StepState(steps[i].State),
			Duration: time.Duration(steps[i].Ms) * time.Millisecond}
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
			Kind: domain.Kind(r.GetString("kind")), ManualDays: r.GetInt("manual_days")})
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
		if twin.ID != item.ID && strings.EqualFold(twin.Name, item.Name) {
			return item, domain.Invalid("another item has this name")
		}
	}
	record.Set("name", item.Name)
	record.Set("kind", string(item.Kind))
	record.Set("manual_days", item.ManualDays)
	if err := s.App.Save(record); err != nil {
		return item, err
	}
	item.ID = record.Id
	return item, nil
}

// Labels implements domain.Labels.
type Labels struct{ App core.App }

// List returns the item of each sorted label.
func (s Labels) List(context.Context) (map[string]string, error) {
	records, err := all(s.App, "label", "text")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(records))
	for _, r := range records {
		out[r.GetString("text")] = r.GetString("item")
	}
	return out, nil
}

// Assign links a label to an item; an empty item ignores the label.
func (s Labels) Assign(_ context.Context, label, itemID string) error {
	record, err := upsert(s.App, "label", "text", label)
	if err != nil {
		return err
	}
	record.Set("item", itemID)
	return s.App.Save(record)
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
		out = append(out, domain.ListEntry{ItemID: r.GetString("item"), AddedAt: at(r, "added_at"), Done: r.GetBool("done")})
	}
	return out, nil
}

// Put creates or replaces the entry of an item.
func (s ShoppingList) Put(_ context.Context, entry domain.ListEntry) error {
	record, err := upsert(s.App, "list_entry", "item", entry.ItemID)
	if err != nil {
		return err
	}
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
