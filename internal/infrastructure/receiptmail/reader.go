// Package receiptmail reads the receipts attached to mails: it checks who sent them, extracts
// the text of the PDF, and gives it to the parser of its shop.
package receiptmail

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/mail"
	"os/exec"
	"strings"
	"time"

	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/carrefour"
	"github.com/yroffin/placard/internal/infrastructure/uticket"
)

const (
	// ShopSender is the address of the receipts of Magasins U.
	ShopSender = "ticket-caisse@eticket.cooperative-u.fr"
	// version 4 reads Carrefour Market and Express, and the weights of Carrefour.
	version = 4
	maxPDF  = 5 << 20
	// shopFile begins the name of the receipt in the mails of Magasins U. The card slip
	// ("Ticket de CB_*.pdf") is left aside on purpose: it holds payment data.
	shopFile = "Ticket de caisse"
)

var (
	errNoPDF    = errors.New("no till receipt attached")
	errUnknown  = errors.New("unknown receipt format")
	errSeveral  = errors.New("several receipts in one mail: send one mail per receipt")
	errStranger = errors.New("the sender is neither a known shop nor someone of the household")
)

// shop knows the receipts of a retailer.
type shop struct {
	retailer   domain.Retailer
	recognises func(text string) bool
	parse      func(text string, loc *time.Location) (domain.Receipt, error)
}

var shops = []shop{
	{domain.RetailerU, uticket.Recognises, uticket.Parse},
	{domain.RetailerCarrefour, carrefour.Recognises, carrefour.Parse},
}

// shopOf returns the only shop that recognises a text.
func shopOf(text string) (shop, bool) {
	var found []shop
	for _, s := range shops {
		if s.recognises(text) {
			found = append(found, s)
		}
	}
	if len(found) != 1 {
		return shop{}, false
	}
	return found[0], true
}

func (s shop) read(text string, loc *time.Location) (domain.Receipt, error) {
	receipt, err := s.parse(text, loc)
	if err != nil {
		receipt = domain.Receipt{}
	}
	receipt.Retailer = s.retailer
	return receipt, err
}

// Reader implements domain.ReceiptReader. It needs the pdftotext program (poppler-utils).
type Reader struct {
	Location *time.Location
	// Allows tells whether an address belongs to the household. Nil: nobody forwards.
	Allows func(email string) bool
}

// Version grows with each change of the parsers that may read more mails.
func (Reader) Version() int { return version }

// Read checks who sent the mail, then reads the receipt attached to it.
func (r Reader) Read(ctx context.Context, m domain.Mail) (domain.Receipt, domain.Sources, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(m.Raw))
	if err != nil {
		return domain.Receipt{}, domain.Sources{}, fmt.Errorf("read mail: %w", err)
	}
	from := ""
	if address, err := mail.ParseAddress(msg.Header.Get("From")); err == nil && len(msg.Header["From"]) == 1 {
		from = address.Address
	}
	var receipt domain.Receipt
	var sources domain.Sources
	switch {
	case strings.EqualFold(from, ShopSender):
		receipt, sources, err = r.readShopMail(ctx, m, msg)
		receipt.Channel = domain.ChannelShopMail
	case r.Allows != nil && r.Allows(from):
		receipt, sources, err = r.readForwarded(ctx, m, msg, from)
		receipt.Channel = domain.ChannelForwarded
	default:
		sources.Mail, err = stored(m.Raw, nothing), errStranger
	}
	return receipt, sources, err
}

// readShopMail reads a mail of Magasins U, which holds a receipt of this shop only.
func (r Reader) readShopMail(ctx context.Context, m domain.Mail, msg *mail.Message) (domain.Receipt, domain.Sources, error) {
	named := func(name string, _ []byte) bool { return strings.HasPrefix(name, shopFile) }
	sources := domain.Sources{Mail: stored(m.Raw, named)}
	if err := authenticated(msg.Header, ShopSender); err != nil {
		return domain.Receipt{}, sources, err
	}
	files, err := attachments(msg)
	if err != nil {
		return domain.Receipt{}, sources, err
	}
	for _, f := range files {
		if !strings.HasPrefix(f.name, shopFile) {
			continue
		}
		if sources.PDF, err = f.content(); err != nil {
			return domain.Receipt{}, sources, err
		}
		if sources.Text, err = pdfText(ctx, sources.PDF); err != nil {
			return domain.Receipt{}, sources, err
		}
		s, known := shopOf(sources.Text)
		if known && s.retailer != domain.RetailerU {
			return domain.Receipt{Retailer: s.retailer}, sources, errors.New("this mail of Magasins U holds the receipt of another shop")
		}
		if !known { // the parser tells why
			if _, err := uticket.Parse(sources.Text, r.Location); err != nil {
				return domain.Receipt{}, sources, err
			}
			return domain.Receipt{}, sources, errUnknown
		}
		receipt, err := s.read(sources.Text, r.Location)
		return receipt, sources, err
	}
	return domain.Receipt{}, sources, errNoPDF
}

// readForwarded reads a mail of the household. Only what it recognises is kept, or the only
// PDF of the mail: others may be anything.
func (r Reader) readForwarded(ctx context.Context, m domain.Mail, msg *mail.Message, from string) (domain.Receipt, domain.Sources, error) {
	sources := domain.Sources{Mail: stored(m.Raw, nothing)}
	if err := forwarder(m, msg.Header, from); err != nil {
		return domain.Receipt{}, sources, err
	}
	files, err := attachments(msg)
	if err != nil {
		return domain.Receipt{}, sources, err
	}
	var pdfs [][]byte
	for _, f := range files {
		if !f.isPDF() {
			continue
		}
		pdf, err := f.content()
		if err != nil {
			return domain.Receipt{}, sources, err
		}
		pdfs = append(pdfs, pdf)
	}
	if len(pdfs) == 0 {
		return domain.Receipt{}, sources, errNoPDF
	}
	if len(pdfs) == 1 {
		receipt, read, err := r.ReadPDF(ctx, pdfs[0])
		read.Mail = stored(m.Raw, only(pdfs[0]))
		return receipt, read, err
	}

	var receipts []domain.Sources
	for _, pdf := range pdfs {
		text, err := pdfText(ctx, pdf)
		if ctx.Err() != nil {
			return domain.Receipt{}, sources, ctx.Err()
		}
		if err != nil {
			continue
		}
		if _, known := shopOf(text); known {
			receipts = append(receipts, domain.Sources{PDF: pdf, Text: text})
		}
	}
	switch len(receipts) {
	case 0:
		return domain.Receipt{}, sources, errUnknown
	case 1:
		read := receipts[0]
		read.Mail = stored(m.Raw, only(read.PDF))
		s, _ := shopOf(read.Text)
		receipt, err := s.read(read.Text, r.Location)
		return receipt, read, err
	}
	return domain.Receipt{}, sources, errSeveral
}

// ReadPDF reads the receipt itself, whatever its shop.
func (r Reader) ReadPDF(ctx context.Context, pdf []byte) (domain.Receipt, domain.Sources, error) {
	sources := domain.Sources{PDF: pdf}
	text, err := pdfText(ctx, pdf)
	if err != nil {
		return domain.Receipt{}, sources, err
	}
	sources.Text = text
	s, known := shopOf(text)
	if !known {
		return domain.Receipt{}, sources, errUnknown
	}
	receipt, err := s.read(text, r.Location)
	return receipt, sources, err
}

func pdfText(ctx context.Context, pdf []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "pdftotext", "-layout", "-enc", "UTF-8", "-", "-")
	cmd.Stdin = bytes.NewReader(pdf)
	var out, problem bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problem
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("pdftotext: %w: %s", err, strings.TrimSpace(problem.String()))
	}
	return out.String(), nil
}
