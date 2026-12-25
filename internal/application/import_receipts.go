// Package application holds the use cases. It depends on the domain only (ADR 0002).
package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/yroffin/placard/internal/domain"
)

// ImportResult counts what an import did.
type ImportResult struct {
	Imported int
	Known    int
	Reread   int
	Failed   int
}

// ImportReceipts turns receipt mails into receipts.
type ImportReceipts struct {
	reader   domain.ReceiptReader
	receipts domain.Receipts
	archive  domain.ReceiptArchive
	imports  domain.Imports
	settle   *SettleList
	clock    domain.Clock
}

// NewImportReceipts builds the use case.
func NewImportReceipts(reader domain.ReceiptReader, receipts domain.Receipts,
	archive domain.ReceiptArchive, imports domain.Imports, settle *SettleList, clock domain.Clock) *ImportReceipts {
	return &ImportReceipts{reader: reader, receipts: receipts, archive: archive, imports: imports, settle: settle, clock: clock}
}

// ImportMails imports mails given as files. Mails already imported are counted as known.
func (u *ImportReceipts) ImportMails(ctx context.Context, mails []domain.Mail) (ImportResult, error) {
	var result ImportResult
	for _, mail := range mails {
		outcome, err := u.read(ctx, mail)
		if err != nil {
			return result, err
		}
		what, err := u.save(ctx, outcome)
		if err != nil {
			return result, err
		}
		switch what {
		case savedNothing:
			result.Failed++
		case savedNew:
			result.Imported++
		case savedAgain:
			result.Reread++
		case savedKnown:
			result.Known++
		}
	}
	_, err := u.settle.Run(ctx)
	return result, err
}

func (u *ImportReceipts) settledMails(ctx context.Context, withoutDMARC bool) (map[string]bool, error) {
	traces, err := u.imports.List(ctx)
	if err != nil {
		return nil, err
	}
	settled := make(map[string]bool, len(traces))
	for _, t := range traces {
		retry := t.Status == domain.ImportFailed && u.reader.Reconsiders(t.Error, withoutDMARC)
		settled[t.MessageID] = t.Settled(u.reader.Version()) && !retry
	}
	return settled, nil
}

// readOutcome is what came out of a mail: a receipt, or the reason why there is none.
type readOutcome struct {
	trace   domain.MailImport
	receipt domain.Receipt
	sources domain.Sources
}

func (o readOutcome) reading() domain.Reading {
	return domain.Reading{Receipt: o.receipt, Sources: o.sources, ReaderVersion: o.trace.ReaderVersion, At: o.trace.At}
}

// read never fails on an unreadable mail: the trace tells it.
func (u *ImportReceipts) read(ctx context.Context, mail domain.Mail) (readOutcome, error) {
	out := readOutcome{trace: domain.MailImport{MessageID: mail.MessageID, ReaderVersion: u.reader.Version(), At: u.clock.Now()}}
	receipt, sources, err := u.reader.Read(ctx, mail)
	out.sources = sources
	out.trace.Retailer, out.trace.Banner, out.trace.Channel = receipt.Retailer, receipt.Banner, receipt.Channel
	if err != nil {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		out.trace.Status, out.trace.Error = domain.ImportFailed, err.Error()
		return out, nil
	}
	out.receipt = receipt
	out.trace.Status, out.trace.ReceiptNumber = domain.ImportDone, receipt.Number
	return out, nil
}

// saved is what became of the receipt of a mail.
type saved int

const (
	savedNothing saved = iota // unreadable
	savedNew
	savedAgain // took the place of an invalidated receipt
	savedKnown
)

// save writes the receipt, if any, then the trace of the mail.
func (u *ImportReceipts) save(ctx context.Context, outcome readOutcome) (saved, error) {
	previous, err := u.imports.Find(ctx, outcome.trace.MessageID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return savedNothing, err
	}
	if outcome.trace.Status == domain.ImportFailed {
		// The mail stays linked to the receipt it once gave.
		outcome.trace.ReceiptNumber = previous.ReceiptNumber
		if err := u.refuse(ctx, previous.ReceiptNumber, outcome.trace.Error); err != nil {
			return savedNothing, err
		}
		return savedNothing, u.imports.Record(ctx, outcome.trace, outcome.sources)
	}
	result, err := u.saveReceipt(ctx, previous.ReceiptNumber, outcome.reading())
	if err != nil {
		return savedNothing, fmt.Errorf("save receipt %s: %w", outcome.receipt.Number, err)
	}
	return result, u.imports.Record(ctx, outcome.trace, outcome.sources)
}

// saveReceipt adds the receipt, or puts it in place of an invalidated one: the receipt of
// the same number, else the one this mail gave before.
func (u *ImportReceipts) saveReceipt(ctx context.Context, previous string, reading domain.Reading) (saved, error) {
	for _, number := range []string{reading.Receipt.Number, previous} {
		invalidated, err := u.invalidated(ctx, number)
		if err != nil {
			return savedNothing, err
		}
		if !invalidated {
			continue
		}
		done, err := u.replace(ctx, number, reading)
		if err != nil {
			return savedNothing, err
		}
		if !done {
			return savedKnown, nil
		}
		return savedAgain, nil
	}
	created, err := u.receipts.Save(ctx, reading)
	if err != nil {
		return savedNothing, err
	}
	if created {
		return savedNew, nil
	}
	return savedKnown, nil
}

func (u *ImportReceipts) invalidated(ctx context.Context, number string) (bool, error) {
	if number == "" {
		return false, nil
	}
	receipt, err := u.archive.Get(ctx, number)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	return receipt.Invalidated, err
}

// replace returns false when the new number belongs to another receipt. The receipt keeps the
// channel it first came by.
func (u *ImportReceipts) replace(ctx context.Context, number string, reading domain.Reading) (bool, error) {
	old, err := u.archive.Get(ctx, number)
	if err != nil {
		return false, err
	}
	if old.Channel != "" {
		reading.Receipt.Channel = old.Channel
	}
	err = u.archive.Replace(ctx, number, reading)
	if errors.Is(err, domain.ErrNumberTaken) {
		return false, u.archive.Refuse(ctx, number, err.Error(), reading.ReaderVersion, reading.At)
	}
	return err == nil, err
}

// refuse notes the failure of a new reading, when the receipt waits for one.
func (u *ImportReceipts) refuse(ctx context.Context, number, reason string) error {
	invalidated, err := u.invalidated(ctx, number)
	if err != nil || !invalidated {
		return err
	}
	return u.archive.Refuse(ctx, number, reason, u.reader.Version(), u.clock.Now())
}

// toReread lists the invalidated receipts this reader has to read again, or every receipt.
func (u *ImportReceipts) toReread(ctx context.Context, every bool) ([]string, error) {
	all, err := u.archive.All(ctx)
	if err != nil {
		return nil, err
	}
	var numbers []string
	for _, r := range all {
		if every || r.ToRead(u.reader.Version()) {
			numbers = append(numbers, r.Number)
		}
	}
	return numbers, nil
}

// reread reads a receipt again from its stored PDF: its mail may be gone. It returns false
// when the receipt stays as it was; the archive tells why.
func (u *ImportReceipts) reread(ctx context.Context, number string) (bool, error) {
	refuse := func(reason string) error {
		return u.archive.Refuse(ctx, number, reason, u.reader.Version(), u.clock.Now())
	}
	pdf, err := u.archive.PDF(ctx, number)
	if errors.Is(err, domain.ErrNotFound) {
		return false, refuse("no PDF was stored for this receipt")
	}
	if err != nil {
		return false, err
	}
	receipt, sources, err := u.reader.ReadPDF(ctx, pdf)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if err != nil {
		return false, refuse(err.Error())
	}
	return u.replace(ctx, number, domain.Reading{Receipt: receipt, Sources: sources,
		ReaderVersion: u.reader.Version(), At: u.clock.Now()})
}
