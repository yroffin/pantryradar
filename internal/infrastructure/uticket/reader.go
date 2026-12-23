package uticket

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"os/exec"
	"strings"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

const (
	// Sender is the address of the receipts.
	Sender = "ticket-caisse@eticket.cooperative-u.fr"
	// senderDomain is the domain Google must have authenticated.
	senderDomain = "eticket.cooperative-u.fr"
	version      = 1
	maxPDF       = 5 << 20
)

// Reader implements domain.ReceiptReader. It needs the pdftotext program (poppler-utils).
type Reader struct{ Location *time.Location }

// Version grows with each change of the parser that may read more mails.
func (Reader) Version() int { return version }

// Read checks who sent the mail, then reads the receipt attached to it.
func (r Reader) Read(ctx context.Context, m domain.Mail) (domain.Receipt, []byte, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(m.Raw))
	if err != nil {
		return domain.Receipt{}, nil, fmt.Errorf("read mail: %w", err)
	}
	if err := checkSender(msg.Header); err != nil {
		return domain.Receipt{}, nil, err
	}
	pdf, err := findPDF(msg.Header.Get("Content-Type"), msg.Body)
	if err != nil {
		return domain.Receipt{}, nil, err
	}
	text, err := pdfText(ctx, pdf)
	if err != nil {
		return domain.Receipt{}, nil, err
	}
	receipt, err := Parse(text, r.Location)
	return receipt, pdf, err
}

// checkSender trusts the verdict of Gmail only: anyone can write any From, and a forged
// receipt would become a purchase. Gmail puts its header above those of the sender.
func checkSender(h mail.Header) error {
	from, err := mail.ParseAddress(h.Get("From"))
	if err != nil || !strings.EqualFold(from.Address, Sender) {
		return errors.New("the sender is not Magasins U")
	}
	verdict := h.Get("Authentication-Results")
	server, results, _ := strings.Cut(verdict, ";")
	if strings.TrimSpace(server) != "mx.google.com" {
		return errors.New("the mail was not checked by Gmail")
	}
	for _, result := range strings.Split(results, ";") {
		fields := strings.Fields(result)
		if len(fields) > 1 && fields[0] == "dmarc=pass" && fields[len(fields)-1] == "header.from="+senderDomain {
			return nil
		}
	}
	return errors.New("the sender is not authenticated (dmarc)")
}

var errNoPDF = errors.New("no till receipt attached")

// findPDF returns "Ticket de caisse_*.pdf". The card slip ("Ticket de CB_*.pdf") is left
// aside on purpose: it holds payment data we have no use for.
func findPDF(contentType string, body io.Reader) ([]byte, error) {
	media, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, fmt.Errorf("content type: %w", err)
	}
	if !strings.HasPrefix(media, "multipart/") {
		return nil, errNoPDF
	}
	parts := multipart.NewReader(body, params["boundary"])
	for {
		part, err := parts.NextRawPart()
		if errors.Is(err, io.EOF) {
			return nil, errNoPDF
		}
		if err != nil {
			return nil, fmt.Errorf("read attachments: %w", err)
		}
		if !strings.HasPrefix(part.FileName(), "Ticket de caisse") {
			continue
		}
		if !strings.EqualFold(part.Header.Get("Content-Transfer-Encoding"), "base64") {
			return nil, errors.New("the receipt is not base64")
		}
		pdf, err := io.ReadAll(io.LimitReader(base64.NewDecoder(base64.StdEncoding, part), maxPDF+1))
		if err != nil {
			return nil, fmt.Errorf("decode the receipt: %w", err)
		}
		if len(pdf) > maxPDF {
			return nil, errors.New("the receipt is too big")
		}
		return pdf, nil
	}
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
