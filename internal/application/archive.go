package application

import (
	"context"

	"github.com/yroffin/placard/internal/domain"
)

// ReceiptFile is a receipt with the mails that brought it.
type ReceiptFile struct {
	domain.ArchivedReceipt
	Mails []domain.MailImport
}

// Archive shows the receipts as captured, and invalidates those badly read.
type Archive struct {
	receipts domain.ReceiptArchive
	imports  domain.Imports
}

// NewArchive builds the use case.
func NewArchive(receipts domain.ReceiptArchive, imports domain.Imports) *Archive {
	return &Archive{receipts: receipts, imports: imports}
}

// List returns every receipt, newest first.
func (u *Archive) List(ctx context.Context) ([]domain.ArchivedReceipt, error) {
	return u.receipts.All(ctx)
}

// Get returns a receipt and its mails.
func (u *Archive) Get(ctx context.Context, number string) (ReceiptFile, error) {
	receipt, err := u.receipts.Get(ctx, number)
	if err != nil {
		return ReceiptFile{}, err
	}
	traces, err := u.imports.List(ctx)
	if err != nil {
		return ReceiptFile{}, err
	}
	file := ReceiptFile{ArchivedReceipt: receipt}
	for _, t := range traces {
		if t.ReceiptNumber == number {
			file.Mails = append(file.Mails, t)
		}
	}
	return file, nil
}

// PDF returns the original file of a receipt.
func (u *Archive) PDF(ctx context.Context, number string) ([]byte, error) {
	return u.receipts.PDF(ctx, number)
}

// Source returns something a mail held.
func (u *Archive) Source(ctx context.Context, importID string, kind domain.SourceKind) ([]byte, error) {
	return u.imports.Source(ctx, importID, kind)
}

// Invalidate sets a receipt aside until the next collection reads it again.
func (u *Archive) Invalidate(ctx context.Context, number string) error {
	return u.receipts.Invalidate(ctx, number)
}
