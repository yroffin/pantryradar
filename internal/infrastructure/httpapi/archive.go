package httpapi

import (
	"mime"
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/domain"
)

type placeJSON struct {
	Name  string `json:"name"`
	Cents int    `json:"cents"`
}

type receiptJSON struct {
	Number      string          `json:"number"`
	PurchasedAt string          `json:"purchasedAt"`
	Store       string          `json:"store"`
	Retailer    domain.Retailer `json:"retailer"`
	Banner      domain.Banner   `json:"banner"`
	Channel     domain.Channel  `json:"channel"`
	TotalCents  int             `json:"totalCents"`
	LineCount   int             `json:"lineCount"`
	Pieces      int             `json:"pieces"`
	Invalidated bool            `json:"invalidated"`
	Problem     string          `json:"problem"`
}

// placedJSON is a receipt of the archive, with its amount in each aisle or department.
type placedJSON struct {
	receiptJSON
	Places []placeJSON `json:"places"`
}

type lineJSON struct {
	Department     string `json:"department"`
	Label          string `json:"label"`
	Cents          int    `json:"cents"`
	Quantity       int    `json:"quantity"`
	WeightGrams    int    `json:"weightGrams"`
	UnitPriceCents int    `json:"unitPriceCents"`
}

type mailJSON struct {
	ID            string              `json:"id"`
	MessageID     string              `json:"messageId"`
	Subject       string              `json:"subject"`
	SentAt        string              `json:"sentAt"` // "" when unknown
	Error         string              `json:"error"`
	At            string              `json:"at"`
	ReaderVersion int                 `json:"readerVersion"`
	Retailer      domain.Retailer     `json:"retailer"`
	Banner        domain.Banner       `json:"banner"`
	Channel       domain.Channel      `json:"channel"`
	Kept          []domain.SourceKind `json:"kept"`
}

func toReceipt(r domain.ArchivedReceipt) receiptJSON {
	return receiptJSON{Number: r.Number, PurchasedAt: r.PurchasedAt.Format(time.RFC3339), Store: r.Store,
		Retailer: r.Retailer, Banner: r.Banner, Channel: r.Channel,
		TotalCents: r.TotalCents, LineCount: len(r.Lines), Pieces: r.Pieces(), Invalidated: r.Invalidated,
		Problem: r.Problem}
}

func toLine(l domain.Line) lineJSON {
	return lineJSON{Department: l.Department, Label: l.Label, Cents: l.AmountCents,
		Quantity: l.Quantity, WeightGrams: l.WeightGrams, UnitPriceCents: l.UnitPriceCents()}
}

func toLines(all []domain.Line) []lineJSON {
	out := make([]lineJSON, 0, len(all))
	for _, l := range all {
		out = append(out, toLine(l))
	}
	return out
}

func toMail(t domain.MailImport) mailJSON {
	sent := ""
	if !t.SentAt.IsZero() {
		sent = t.SentAt.Format(time.RFC3339)
	}
	return mailJSON{ID: t.ID, MessageID: t.MessageID, Subject: t.Subject, SentAt: sent, Error: t.Error, At: t.At.Format(time.RFC3339),
		ReaderVersion: t.ReaderVersion, Retailer: t.Retailer, Banner: t.Banner, Channel: t.Channel, Kept: append([]domain.SourceKind{}, t.Kept...)}
}

func (a API) receipts(e *core.RequestEvent) error {
	all, err := a.Archive.List(e.Request.Context())
	out := make([]placedJSON, 0, len(all))
	for _, r := range all {
		placed := placedJSON{toReceipt(r.ArchivedReceipt), make([]placeJSON, 0, len(r.Places))}
		for _, p := range r.Places {
			placed.Places = append(placed.Places, placeJSON{Name: p.Place, Cents: p.AmountCents})
		}
		out = append(out, placed)
	}
	return answer(e, out, err)
}

func (a API) receipt(e *core.RequestEvent) error {
	file, err := a.Archive.Get(e.Request.Context(), e.Request.PathValue("number"))
	if err != nil {
		return answer(e, nil, err)
	}
	mails := make([]mailJSON, 0, len(file.Mails))
	for _, t := range file.Mails {
		mails = append(mails, toMail(t))
	}
	readAt := ""
	if !file.ReadAt.IsZero() {
		readAt = file.ReadAt.Format(time.RFC3339)
	}
	return e.JSON(http.StatusOK, struct {
		receiptJSON
		Lines         []lineJSON `json:"lines"`
		Text          string     `json:"text"`
		HasPDF        bool       `json:"hasPdf"`
		ReaderVersion int        `json:"readerVersion"`
		ReadAt        string     `json:"readAt"`
		Mails         []mailJSON `json:"mails"`
	}{toReceipt(file.ArchivedReceipt), toLines(file.Lines), file.Text, file.HasPDF, file.ReaderVersion, readAt, mails})
}

func (a API) invalidateReceipt(e *core.RequestEvent) error {
	return answer(e, nil, a.Archive.Invalidate(e.Request.Context(), e.Request.PathValue("number")))
}

func (a API) receiptPDF(e *core.RequestEvent) error {
	number := e.Request.PathValue("number")
	content, err := a.Archive.PDF(e.Request.Context(), number)
	return download(e, content, "application/pdf", number+".pdf", err)
}

func (a API) importSource(e *core.RequestEvent) error {
	id, kind := e.Request.PathValue("id"), domain.SourceKind(e.Request.PathValue("kind"))
	types := map[domain.SourceKind][2]string{
		domain.SourcePDF:  {"application/pdf", ".pdf"},
		domain.SourceText: {"text/plain; charset=utf-8", ".txt"},
		domain.SourceMail: {"message/rfc822", ".eml"},
	}
	content, err := a.Archive.Source(e.Request.Context(), id, kind)
	return download(e, content, types[kind][0], id+types[kind][1], err)
}

// download sends a file that came by mail: always saved, never opened by the browser as a
// page of the app, nor kept in its cache.
func download(e *core.RequestEvent, content []byte, contentType, name string, err error) error {
	if err != nil {
		return answer(e, nil, err)
	}
	h := e.Response.Header()
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	return e.Blob(http.StatusOK, contentType, content)
}
