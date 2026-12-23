package uticket

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

var paris = time.FixedZone("CET", 3600)

func text(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/ticket.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func check(t *testing.T, r domain.Receipt) {
	t.Helper()
	if r.Number != "00001-20261218-009-12345" || r.TotalCents != 3530 || len(r.Lines) != 4 {
		t.Fatalf("got %+v", r)
	}
	if !r.PurchasedAt.Equal(time.Date(2026, 12, 18, 17, 11, 10, 0, time.UTC)) {
		t.Errorf("date %v", r.PurchasedAt)
	}
	want := []domain.Line{
		{Department: "BOUCH.LS (UVCI)", Label: "SAUCE POIVRE 120G MARQUE", AmountCents: 448, Quantity: 2},
		{Department: "BOUCHERIE TRADT.", Label: "BAVETTE A GRILLER", AmountCents: 2537, Quantity: 1, WeightGrams: 840},
		{Department: "LAITS ET DERIVES", Label: "BEURRE DX PLAQ.250G", AmountCents: 265, Quantity: 1},
		{Department: "LAITS ET DERIVES", Label: "CR.UHT ENT.30% 2X25CL", AmountCents: 280, Quantity: 1},
	}
	for i, w := range want {
		if r.Lines[i] != w {
			t.Errorf("line %d: got %+v, want %+v", i, r.Lines[i], w)
		}
	}
}

func TestParse(t *testing.T) {
	r, err := Parse(text(t), paris)
	if err != nil {
		t.Fatal(err)
	}
	check(t, r)
}

func TestParseRefusesWhatItDoesNotUnderstand(t *testing.T) {
	for name, change := range map[string][2]string{
		"wrong total":      {"35,30 €", "35,31 €"},
		"wrong line count": {"d'article 4", "d'article 5"},
		"wrong pieces":     {"[5]", "[6]"},
		"unknown line":     {"    Pesée manuelle", "    REMISE IMMEDIATE"},
		"not a sale":       {"*** VENTE ***", "*** RETOUR ***"},
		"no footer":        {"18/12/26", "--"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(strings.ReplaceAll(text(t), change[0], change[1]), paris); err == nil {
				t.Error("must be refused")
			}
		})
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
	r, pdf, err := Reader{Location: paris}.Read(context.Background(), domain.Mail{Raw: mailFile(t)})
	if err != nil {
		t.Fatal(err)
	}
	check(t, r)
	if !bytes.HasPrefix(pdf, []byte("%PDF")) {
		t.Error("the receipt PDF must be returned, not the card slip")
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
