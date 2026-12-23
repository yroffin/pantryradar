// Package application holds the use cases. It depends on the domain only (ADR 0002).
package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/yroffin/placard/internal/domain"
)

// ImportResult counts what an import did.
type ImportResult struct {
	Imported int
	Known    int
	Failed   int
}

// ImportReceipts reads receipt mails into the store.
type ImportReceipts struct {
	mailbox  domain.Mailbox
	reader   domain.ReceiptReader
	receipts domain.Receipts
	imports  domain.Imports
	settle   *SettleList
	clock    domain.Clock
	running  sync.Mutex
}

// NewImportReceipts builds the use case. mailbox may be nil: only ImportMail works then.
func NewImportReceipts(mailbox domain.Mailbox, reader domain.ReceiptReader, receipts domain.Receipts,
	imports domain.Imports, settle *SettleList, clock domain.Clock) *ImportReceipts {
	return &ImportReceipts{mailbox: mailbox, reader: reader, receipts: receipts, imports: imports,
		settle: settle, clock: clock}
}

// HasMailbox tells whether a scan is possible.
func (u *ImportReceipts) HasMailbox() bool { return u.mailbox != nil }

// Scan imports every new receipt mail of the mailbox. One scan runs at a time.
func (u *ImportReceipts) Scan(ctx context.Context) (ImportResult, error) {
	var result ImportResult
	if u.mailbox == nil {
		return result, domain.ErrNoMailbox
	}
	if !u.running.TryLock() {
		return result, domain.ErrBusy
	}
	defer u.running.Unlock()

	settled, err := u.settledMails(ctx)
	if err != nil {
		return result, err
	}
	scanErr := u.mailbox.Each(ctx, func(id string) bool { return settled[id] }, func(mail domain.Mail) error {
		return u.importOne(ctx, mail, &result)
	})
	// Receipts read before a failure are kept: the list must reflect them.
	if err := u.settle.Run(ctx); err != nil {
		return result, err
	}
	return result, scanErr
}

// ImportMails imports mails given as files. Mails already imported are counted as known.
func (u *ImportReceipts) ImportMails(ctx context.Context, mails []domain.Mail) (ImportResult, error) {
	var result ImportResult
	u.running.Lock()
	defer u.running.Unlock()
	for _, mail := range mails {
		if err := u.importOne(ctx, mail, &result); err != nil {
			return result, err
		}
	}
	return result, u.settle.Run(ctx)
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

// importOne never stops on an unreadable mail: it records the failure. It only
// returns the errors of the store.
func (u *ImportReceipts) importOne(ctx context.Context, mail domain.Mail, result *ImportResult) error {
	trace := domain.MailImport{MessageID: mail.MessageID, ReaderVersion: u.reader.Version(), At: u.clock.Now()}
	receipt, pdf, err := u.reader.Read(ctx, mail)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		result.Failed++
		trace.Status, trace.Error = domain.ImportFailed, err.Error()
		return u.imports.Record(ctx, trace)
	}
	created, err := u.receipts.Save(ctx, receipt, pdf)
	if err != nil {
		return fmt.Errorf("save receipt %s: %w", receipt.Number, err)
	}
	if created {
		result.Imported++
	} else {
		result.Known++
	}
	trace.Status, trace.ReceiptNumber = domain.ImportDone, receipt.Number
	return u.imports.Record(ctx, trace)
}
