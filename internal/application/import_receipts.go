// Package application holds the use cases. It depends on the domain only (ADR 0002).
package application

import (
	"context"
	"fmt"

	"github.com/yroffin/placard/internal/domain"
)

// ImportResult counts what an import did.
type ImportResult struct {
	Imported int
	Known    int
	Failed   int
}

// ImportReceipts turns receipt mails into receipts.
type ImportReceipts struct {
	reader   domain.ReceiptReader
	receipts domain.Receipts
	imports  domain.Imports
	settle   *SettleList
	clock    domain.Clock
}

// NewImportReceipts builds the use case.
func NewImportReceipts(reader domain.ReceiptReader, receipts domain.Receipts,
	imports domain.Imports, settle *SettleList, clock domain.Clock) *ImportReceipts {
	return &ImportReceipts{reader: reader, receipts: receipts, imports: imports, settle: settle, clock: clock}
}

// ImportMails imports mails given as files. Mails already imported are counted as known.
func (u *ImportReceipts) ImportMails(ctx context.Context, mails []domain.Mail) (ImportResult, error) {
	var result ImportResult
	for _, mail := range mails {
		outcome, err := u.read(ctx, mail)
		if err != nil {
			return result, err
		}
		created, err := u.save(ctx, outcome)
		switch {
		case err != nil:
			return result, err
		case outcome.trace.Status == domain.ImportFailed:
			result.Failed++
		case created:
			result.Imported++
		default:
			result.Known++
		}
	}
	_, err := u.settle.Run(ctx)
	return result, err
}

func (u *ImportReceipts) settledMails(ctx context.Context) (map[string]bool, error) {
	traces, err := u.imports.List(ctx)
	if err != nil {
		return nil, err
	}
	settled := make(map[string]bool, len(traces))
	for _, t := range traces {
		settled[t.MessageID] = t.Settled(u.reader.Version())
	}
	return settled, nil
}

// readOutcome is what came out of a mail: a receipt, or the reason why there is none.
type readOutcome struct {
	trace   domain.MailImport
	receipt domain.Receipt
	pdf     []byte
}

// read never fails on an unreadable mail: the trace tells it.
func (u *ImportReceipts) read(ctx context.Context, mail domain.Mail) (readOutcome, error) {
	out := readOutcome{trace: domain.MailImport{MessageID: mail.MessageID, ReaderVersion: u.reader.Version(), At: u.clock.Now()}}
	receipt, pdf, err := u.reader.Read(ctx, mail)
	if err != nil {
		if ctx.Err() != nil {
			return out, ctx.Err()
		}
		out.trace.Status, out.trace.Error = domain.ImportFailed, err.Error()
		return out, nil
	}
	out.receipt, out.pdf = receipt, pdf
	out.trace.Status, out.trace.ReceiptNumber = domain.ImportDone, receipt.Number
	return out, nil
}

// save writes the receipt, if any, then the trace of the mail. It returns false when the
// receipt was already there.
func (u *ImportReceipts) save(ctx context.Context, outcome readOutcome) (bool, error) {
	created := false
	if outcome.trace.Status == domain.ImportDone {
		var err error
		if created, err = u.receipts.Save(ctx, outcome.receipt, outcome.pdf); err != nil {
			return false, fmt.Errorf("save receipt %s: %w", outcome.receipt.Number, err)
		}
	}
	return created, u.imports.Record(ctx, outcome.trace)
}
