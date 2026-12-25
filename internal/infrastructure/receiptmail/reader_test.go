package receiptmail

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/uticket"
)

var paris = time.FixedZone("CET", 3600)

func check(t *testing.T, r domain.Receipt) {
	t.Helper()
	if r.Number != "00001-20261218-009-12345" || r.TotalCents != 3530 || len(r.Lines) != 4 ||
		r.Retailer != domain.RetailerU || r.Channel != domain.ChannelShopMail {
		t.Fatalf("got %+v", r)
	}
}

func mailFile(t *testing.T) []byte {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext is not installed (poppler-utils)")
	}
	raw, err := os.ReadFile("testdata/receipt.eml")
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestReadMail(t *testing.T) {
	r, sources, err := Reader{Location: paris}.Read(context.Background(), domain.Mail{Raw: mailFile(t)})
	if err != nil {
		t.Fatal(err)
	}
	check(t, r)
	if !bytes.HasPrefix(sources.PDF, []byte("%PDF")) {
		t.Error("the receipt PDF must be returned, not the card slip")
	}
	if again, err := uticket.Parse(sources.Text, paris); err != nil || again.Number != r.Number {
		t.Errorf("the text must be the one parsed: %v", err)
	}
}

// cardSlip is the content of the card slip of the fixture, in base64.
const cardSlip = "bm90IGEgcGRm"

func TestTheStoredMailLeavesTheCardSlipOut(t *testing.T) {
	raw := mailFile(t)
	if !bytes.Contains(raw, []byte(cardSlip)) {
		t.Fatal("the fixture has no card slip")
	}
	reader := Reader{Location: paris}
	_, sources, err := reader.Read(context.Background(), domain.Mail{Raw: raw})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sources.Mail, []byte(cardSlip)) {
		t.Error("the card slip was kept")
	}
	if !bytes.Contains(sources.Mail, []byte("Bonjour")) || !bytes.Contains(sources.Mail, []byte("Ticket de CB_")) {
		t.Error("the text and the names of the attachments must be kept")
	}
	// What is stored is enough to replay the reading.
	r, _, err := reader.Read(context.Background(), domain.Mail{Raw: sources.Mail})
	if err != nil {
		t.Fatal(err)
	}
	check(t, r)

	for name, change := range map[string][2]string{
		"renamed":           {"Ticket de CB_", "Paiement_"},
		"no file name":      {`; filename="Ticket de CB_18122026-181114.pdf"`, ""},
		"no content type":   {`multipart/mixed; boundary="`, `broken boundary="`},
		"cut in the middle": {cardSlip, cardSlip + "\r\n--===============0190874538763543695==\r\nbroken"},
	} {
		t.Run(name, func(t *testing.T) {
			changed := bytes.Replace(raw, []byte(change[0]), []byte(change[1]), 1)
			if bytes.Equal(changed, raw) {
				t.Fatal("the fixture did not change")
			}
			_, sources, _ := reader.Read(context.Background(), domain.Mail{Raw: changed})
			if len(sources.Mail) == 0 || bytes.Contains(sources.Mail, []byte(cardSlip)) {
				t.Errorf("got %q", sources.Mail)
			}
		})
	}
}

func TestAFailedReadingKeepsItsSources(t *testing.T) {
	_, sources, err := Reader{Location: paris}.ReadPDF(context.Background(), []byte("not a pdf"))
	if err == nil || string(sources.PDF) != "not a pdf" {
		t.Errorf("got %v, %q", err, sources.PDF)
	}
	raw := bytes.Replace(mailFile(t), []byte("dmarc=pass"), []byte("dmarc=fail"), 1)
	if _, sources, err := (Reader{Location: paris}).Read(context.Background(), domain.Mail{Raw: raw}); err == nil || len(sources.Mail) == 0 {
		t.Errorf("got %v, %d bytes", err, len(sources.Mail))
	}
}

// withoutVerdict is the header of a mail sent before the shop published a DMARC policy.
func withoutVerdict(t *testing.T) []byte {
	t.Helper()
	raw := mailFile(t)
	changed := bytes.Replace(raw, []byte("; dmarc=pass (p=REJECT\n sp=REJECT dis=NONE) header.from=eticket.cooperative-u.fr"), nil, 1)
	if bytes.Equal(changed, raw) {
		changed = bytes.Replace(raw, []byte("; dmarc=pass (p=REJECT\r\n sp=REJECT dis=NONE) header.from=eticket.cooperative-u.fr"), nil, 1)
	}
	if bytes.Contains(changed, []byte("dmarc")) {
		t.Fatal("the fixture did not change")
	}
	return changed
}

func TestAMailWithoutDMARCIsAcceptedOnDemand(t *testing.T) {
	raw := withoutVerdict(t)
	strict, open := Reader{Location: paris}, Reader{Location: paris, AcceptWithoutDMARC: true}
	_, sources, err := strict.Read(t.Context(), domain.Mail{Raw: raw})
	if err == nil || err.Error() != "signed by the shop, but without dmarc verdict (dmarc=none, dkim=pass, spf=pass)" {
		t.Fatalf("got %v", err)
	}
	if sources.Subject != "Votre ticket de caisse" || !sources.SentAt.Equal(time.Date(2026, 12, 18, 17, 11, 14, 0, time.UTC)) {
		t.Errorf("a refused mail tells its subject and date, got %q, %v", sources.Subject, sources.SentAt)
	}
	if strict.Reconsiders(err.Error(), false) || !strict.Reconsiders(err.Error(), true) || !open.Reconsiders(err.Error(), false) || open.Reconsiders(errNoPDF.Error(), true) {
		t.Error("only the setting, or the choice of a person, makes this mail read again")
	}
	for name, read := range map[string]func() (domain.Receipt, domain.Sources, error){
		"setting": func() (domain.Receipt, domain.Sources, error) {
			return open.Read(t.Context(), domain.Mail{Raw: raw})
		},
		"choice": func() (domain.Receipt, domain.Sources, error) {
			return strict.Read(t.Context(), domain.Mail{Raw: raw, WithoutDMARC: true})
		},
	} {
		r, _, err := read()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		check(t, r)
	}
}

func TestTheOptionStillRefusesTheOthers(t *testing.T) {
	open := Reader{Location: paris, AcceptWithoutDMARC: true, Allows: func(email string) bool { return email == "ann@example.com" }}
	unsigned := withoutVerdict(t)
	for name, c := range map[string]struct {
		raw    []byte
		reason string
	}{
		"dmarc failed":       {bytes.Replace(mailFile(t), []byte("dmarc=pass"), []byte("dmarc=fail"), 1), "(dmarc=fail, dkim=pass, spf=pass)"},
		"signature failed":   {bytes.Replace(unsigned, []byte("dkim=pass"), []byte("dkim=fail"), 1), "(dmarc=none, dkim=fail, spf=pass)"},
		"signed by another":  {bytes.Replace(unsigned, []byte("header.i=@"), []byte("header.i=@not"), 1), "(dmarc=none, dkim=none, spf=pass)"},
		"signed by a parent": {bytes.Replace(unsigned, []byte("header.i=@eticket."), []byte("header.i=@"), 1), "(dmarc=none, dkim=none, spf=pass)"},
		"other server":       {bytes.Replace(unsigned, []byte("mx.google.com"), []byte("mx.example.com"), 1), errUnchecked.Error()},
		// The option is about the shops: the household has its own proof (ADR 0017).
		"household": {forwardedMail("ann@example.com", "Authentication-Results: mx.google.com; dkim=pass header.i=@example.com\r\n", pdfOf(carrefourText(t))),
			"(dmarc=none, dkim=pass, spf=none)"},
	} {
		_, _, err := open.Read(t.Context(), domain.Mail{Raw: c.raw})
		if err == nil || !strings.Contains(err.Error(), c.reason) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestTheSubjectIsDecodedAndCut(t *testing.T) {
	for written, want := range map[string]string{
		"=?utf-8?q?Re=C3=A7u?=": "Reçu", "=?unknown?q?x?=": "=?unknown?q?x?=", "": "", strings.Repeat("é", 300): strings.Repeat("é", 200),
	} {
		if got := subject(map[string][]string{"Subject": {written}}); got != want {
			t.Errorf("%q: got %q", written, got)
		}
	}
	if !sentAt(map[string][]string{"Date": {"someday"}}).IsZero() {
		t.Error("a wrong date is no date")
	}
}

func TestReadRefusesForgedMails(t *testing.T) {
	raw := mailFile(t)
	for name, change := range map[string][2]string{
		"other sender":        {"<ticket-caisse@eticket.cooperative-u.fr>", "<ticket-caisse@example.com>"},
		"dmarc failed":        {"dmarc=pass", "dmarc=fail"},
		"other server":        {"mx.google.com", "mx.example.com"},
		"forged header below": {"Authentication-Results: mx.google.com;", "Authentication-Results: mx.google.com; dmarc=fail header.from=eticket.cooperative-u.fr\r\nAuthentication-Results: mx.google.com;"},
	} {
		t.Run(name, func(t *testing.T) {
			forged := bytes.Replace(raw, []byte(change[0]), []byte(change[1]), 1)
			if bytes.Equal(forged, raw) {
				t.Fatal("the fixture did not change")
			}
			if _, _, err := (Reader{Location: paris}).Read(context.Background(), domain.Mail{Raw: forged}); err == nil {
				t.Error("must be refused")
			}
		})
	}
}

// pdfOf makes a PDF whose text is laid out as given.
func pdfOf(text string) []byte {
	var page strings.Builder
	page.WriteString("BT /F1 8 Tf 10 TL 20 770 Td\n")
	for _, line := range strings.Split(text, "\n") {
		line = strings.NewReplacer("€", "\\200", "à", "\\340", "é", "\\351", "’", "\\222", "(", "\\(", ")", "\\)").Replace(line)
		fmt.Fprintf(&page, "(%s) Tj T*\n", line)
	}
	page.WriteString("ET")
	var out bytes.Buffer
	var offsets []int
	out.WriteString("%PDF-1.4\n")
	for i, object := range []string{
		"<</Type/Catalog/Pages 2 0 R>>",
		"<</Type/Pages/Kids[3 0 R]/Count 1>>",
		"<</Type/Page/Parent 2 0 R/MediaBox[0 0 612 792]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>",
		fmt.Sprintf("<</Length %d>>stream\n%s\nendstream", page.Len(), page.String()),
		"<</Type/Font/Subtype/Type1/BaseFont/Courier/Encoding/WinAnsiEncoding>>",
	} {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	start := out.Len()
	out.WriteString("xref\n0 6\n0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&out, "trailer <</Size 6/Root 1 0 R>>\nstartxref\n%d\n%%%%EOF\n", start)
	return out.Bytes()
}

func fixture(t *testing.T, file string) string {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext is not installed (poppler-utils)")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func carrefourText(t *testing.T) string { return fixture(t, "../carrefour/testdata/ticket.txt") }

const gmailSaysAnn = "Authentication-Results: mx.google.com; dmarc=pass (p=NONE) header.from=example.com\r\n"

// forwardedMail is written as an iPhone does: no subject, the PDF inline, a signature below.
func forwardedMail(from, verdict string, pdfs ...[]byte) []byte {
	var out strings.Builder
	out.WriteString(verdict + "From: Ann <" + from + ">\r\nTo: ann+tickets@example.com\r\nMessage-Id: <1@example.com>\r\n" +
		"Content-Type: multipart/mixed; boundary=limit\r\n\r\n--limit\r\nContent-Type: text/plain\r\n\r\n\r\n")
	for i, pdf := range pdfs {
		fmt.Fprintf(&out, "--limit\r\nContent-Type: application/pdf;\r\n\tname=%d.pdf\r\nContent-Disposition: inline;\r\n\tfilename=%d.pdf\r\n"+
			"Content-Transfer-Encoding: base64\r\n\r\n%s\r\n", i, i, base64.StdEncoding.EncodeToString(pdf))
	}
	out.WriteString("--limit\r\nContent-Type: text/plain\r\n\r\nRegards\r\n--limit--\r\n")
	return []byte(out.String())
}

func household() Reader {
	return Reader{Location: paris, Allows: func(email string) bool { return strings.EqualFold(email, "ann@example.com") }}
}

func TestReadAForwardedReceipt(t *testing.T) {
	pdf := pdfOf(carrefourText(t))
	for name, m := range map[string]domain.Mail{
		"sent to oneself":           {Raw: forwardedMail("ann@example.com", "", pdf), Sent: true},
		"authenticated by Gmail":    {Raw: forwardedMail("Ann@Example.com", gmailSaysAnn, pdf)},
		"file, sent to oneself":     {Raw: forwardedMail("ann@example.com", "", pdf), File: true},
		"with an unrelated PDF too": {Raw: forwardedMail("ann@example.com", "", pdfOf("private"), pdf), Sent: true},
	} {
		t.Run(name, func(t *testing.T) {
			r, sources, err := household().Read(t.Context(), m)
			if err != nil {
				t.Fatal(err)
			}
			if r.Number != "carrefour-0001-20261218-2-34" || r.Store != "0001" || r.TotalCents != 933 || len(r.Lines) != 3 ||
				!r.PurchasedAt.Equal(time.Date(2026, 12, 18, 17, 11, 0, 0, time.UTC)) ||
				r.Retailer != domain.RetailerCarrefour || r.Channel != domain.ChannelForwarded {
				t.Errorf("got %+v", r)
			}
			if !bytes.Equal(sources.PDF, pdf) || sources.Text == "" || !bytes.Contains(sources.Mail, []byte("Regards")) ||
				!bytes.Contains(sources.Mail, []byte(base64.StdEncoding.EncodeToString(pdf))) {
				t.Error("the receipt, its text and its mail must be kept")
			}
			if bytes.Contains(sources.Mail, []byte(base64.StdEncoding.EncodeToString(pdfOf("private")))) {
				t.Error("the other PDF was kept")
			}
		})
	}
}

func TestReadAForwardedReceiptOfSuperU(t *testing.T) {
	r, _, err := household().Read(t.Context(), domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf(fixture(t, "../uticket/testdata/ticket.txt"))), Sent: true})
	if err != nil || r.Number != "00001-20261218-009-12345" || r.Retailer != domain.RetailerU || r.Channel != domain.ChannelForwarded {
		t.Errorf("got %+v, %v", r, err)
	}
}

func TestReadTheOtherShopsOfCarrefour(t *testing.T) {
	for file, want := range map[string]domain.Receipt{
		"market":  {Number: "carrefour-0002-20261030-3-3125", Banner: domain.BannerMarket},
		"express": {Number: "carrefour-0003-20261203-1-56", Banner: domain.BannerExpress},
	} {
		pdf := pdfOf(fixture(t, "../carrefour/testdata/"+file+".txt"))
		r, _, err := household().Read(t.Context(), domain.Mail{Raw: forwardedMail("ann@example.com", "", pdf), Sent: true})
		if err != nil || r.Number != want.Number || r.Banner != want.Banner || r.Retailer != domain.RetailerCarrefour {
			t.Errorf("%s: got %+v, %v", file, r, err)
		}
	}
	// The mails an older version could not read are read again.
	if trace := (domain.MailImport{Status: domain.ImportFailed, ReaderVersion: 4}); trace.Settled(household().Version()) {
		t.Error("the version of the reader must grow")
	}
}

func TestReadRefusesForwardedMails(t *testing.T) {
	text := carrefourText(t)
	pdf := pdfOf(text)
	const known, unknown = domain.RetailerCarrefour, domain.Retailer("")
	for name, c := range map[string]struct {
		mail     domain.Mail
		reason   string
		retailer domain.Retailer
		keepsPDF bool
	}{
		"stranger":          {domain.Mail{Raw: forwardedMail("eve@example.com", gmailSaysAnn, pdf), Sent: true}, errStranger.Error(), unknown, false},
		"no verdict":        {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdf)}, "not checked by Gmail", unknown, false},
		"dmarc failed":      {domain.Mail{Raw: forwardedMail("ann@example.com", strings.Replace(gmailSaysAnn, "pass", "fail", 1), pdf)}, "not authenticated", unknown, false},
		"other domain":      {domain.Mail{Raw: forwardedMail("ann@example.com", strings.Replace(gmailSaysAnn, "from=", "from=not", 1), pdf)}, "not authenticated", unknown, false},
		"file, dmarc fails": {domain.Mail{Raw: forwardedMail("ann@example.com", strings.Replace(gmailSaysAnn, "pass", "fail", 1), pdf), File: true}, "not authenticated", unknown, false},
		"two senders": {domain.Mail{Raw: append([]byte("From: ann@example.com\r\n"), forwardedMail("eve@example.com", gmailSaysAnn, pdf)...)},
			errStranger.Error(), unknown, false},
		"no PDF":         {domain.Mail{Raw: forwardedMail("ann@example.com", ""), Sent: true}, errNoPDF.Error(), unknown, false},
		"unknown format": {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf("Facture")), Sent: true}, errUnknown.Error(), unknown, true},
		"shop only":      {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf(strings.Replace(text, "QTE x P.U.", "", 1))), Sent: true}, errUnknown.Error(), unknown, true},
		"header only":    {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf(strings.Replace(text, "CONTACT", "", 1))), Sent: true}, errUnknown.Error(), unknown, true},
		"unknown line":   {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf(strings.Replace(text, "5.5%    X6", "REMISE  X6", 1))), Sent: true}, "unknown line", known, true},
		"wrong total":    {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf(strings.Replace(text, "9.33", "9.34", 1))), Sent: true}, "add up", known, true},
		"two receipts": {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdf, pdfOf(strings.Replace(text, " 2 34 ", " 2 35 ", 1))), Sent: true},
			errSeveral.Error(), unknown, false},
		"several unknown": {domain.Mail{Raw: forwardedMail("ann@example.com", "", pdfOf("a"), pdfOf("b")), Sent: true}, errUnknown.Error(), unknown, false},
	} {
		t.Run(name, func(t *testing.T) {
			r, sources, err := household().Read(t.Context(), c.mail)
			if err == nil || !strings.Contains(err.Error(), c.reason) {
				t.Fatalf("got %v, want %q", err, c.reason)
			}
			if r.Number != "" || r.Retailer != c.retailer || (r.Channel == domain.ChannelForwarded) == errors.Is(err, errStranger) {
				t.Errorf("got %+v", r)
			}
			if len(sources.Mail) == 0 || (len(sources.PDF) > 0) != c.keepsPDF {
				t.Errorf("kept %d bytes of mail, %d of PDF", len(sources.Mail), len(sources.PDF))
			}
		})
	}
}

func TestReadAPDFAgain(t *testing.T) {
	r, _, err := household().ReadPDF(t.Context(), pdfOf(carrefourText(t)))
	if err != nil || r.Number != "carrefour-0001-20261218-2-34" || r.Retailer != domain.RetailerCarrefour {
		t.Errorf("got %+v, %v", r, err)
	}
}

func TestAFileMayHoldAnInvoiceThatMailsDoNot(t *testing.T) {
	text := fixture(t, "../fourgon/testdata/invoice.txt")
	r, sources, err := household().ReadPDF(t.Context(), pdfOf(text))
	if err != nil || r.Number != "lefourgon-LF-2026-12-15-1000042" || r.Retailer != domain.RetailerFourgon || r.TotalCents != 4043 || sources.Text == "" {
		t.Errorf("got %+v, %v", r, err)
	}
	for name, mail := range map[string][]byte{
		"alone":        forwardedMail("ann@example.com", "", pdfOf(text)),
		"with another": forwardedMail("ann@example.com", "", pdfOf(text), pdfOf("private")),
	} {
		r, _, err := household().Read(t.Context(), domain.Mail{Raw: mail, Sent: true})
		if !errors.Is(err, errUnknown) || r.Retailer != "" {
			t.Errorf("%s: got %+v, %v", name, r, err)
		}
	}
}

func TestAnUnreadableReceiptTellsItsBanner(t *testing.T) {
	r, _, err := household().ReadPDF(t.Context(), pdfOf(strings.Replace(carrefourText(t), "9.33", "9.34", 1)))
	if err == nil || r.Retailer != domain.RetailerCarrefour || r.Banner != domain.BannerContact || r.Number != "" || r.Lines != nil {
		t.Errorf("got %+v, %v", r, err)
	}
}

func TestAttachmentsWithinParts(t *testing.T) {
	inside := forwardedMail("ann@example.com", "", pdfOf(carrefourText(t)))
	_, body, _ := bytes.Cut(inside, []byte("\r\n\r\n"))
	raw := "From: ann@example.com\r\nContent-Type: multipart/mixed; boundary=outer\r\n\r\n--outer\r\n" +
		"Content-Type: multipart/related; boundary=limit\r\n\r\n" + string(body) + "\r\n--outer--\r\n"
	if r, _, err := household().Read(t.Context(), domain.Mail{Raw: []byte(raw), Sent: true}); err != nil || r.TotalCents != 933 {
		t.Errorf("got %+v, %v", r, err)
	}
}
