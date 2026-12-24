package carrefour

import (
	"os"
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

func TestParse(t *testing.T) {
	r, err := Parse(text(t), paris)
	if err != nil {
		t.Fatal(err)
	}
	// Partly paid with loyalty money: the total is what was bought.
	if r.Number != "carrefour-0001-20261218-2-34" || r.Store != "0001" || r.TotalCents != 933 || len(r.Lines) != 3 {
		t.Fatalf("got %+v", r)
	}
	if !r.PurchasedAt.Equal(time.Date(2026, 12, 18, 17, 11, 0, 0, time.UTC)) {
		t.Errorf("date %v", r.PurchasedAt)
	}
	for i, want := range []domain.Line{
		{Label: "1.5L COLA IMAGINAIRE", AmountCents: 352, Quantity: 2},
		{Label: "X6 OEUFS BIO", AmountCents: 316, Quantity: 1},
		{Label: "2X4G STICK LEVRES HY", AmountCents: 265, Quantity: 1},
	} {
		if r.Lines[i] != want {
			t.Errorf("line %d: got %+v, want %+v", i, r.Lines[i], want)
		}
	}
}

func TestParseRefusesWhatItDoesNotUnderstand(t *testing.T) {
	for name, change := range map[string][2]string{
		"unknown line":       {"5.5%    X6 OEUFS BIO  ", "REMISE IMMEDIATE      "},
		"quantity and price": {"2 x 1.76", "1 x 1.76"},
		"none":               {"1 x 3.16", "0 x 3.16"},
		"wrong total":        {"9.33€", "9.34€"},
		"wrong payments":     {"7.33€", "7.32€"},
		"no payment":         {"Payé par", ""},
		"two dates":          {"18/12/2026", "17/12/2026"},
		"no first date":      {"18/12/2026 à 18h11", ""},
		"no last line":       {"18.12.26 18:11", "--"},
		"impossible date":    {"18", "38"},
	} {
		t.Run(name, func(t *testing.T) {
			changed := strings.ReplaceAll(text(t), change[0], change[1])
			if changed == text(t) {
				t.Fatal("the fixture did not change")
			}
			if r, err := Parse(changed, paris); err == nil {
				t.Errorf("must be refused, got %+v", r)
			}
		})
	}
	head, tail, _ := strings.Cut(text(t), "5.5%")
	_, tail, _ = strings.Cut(tail, "2.65         2.65")
	if _, err := Parse(head+tail, paris); err == nil || err.Error() != "no article" {
		t.Errorf("got %v", err)
	}
}

func TestRecognises(t *testing.T) {
	whole := text(t)
	if !Recognises(whole) || !Recognises(strings.Replace(whole, "VILLE IMAGINAIRE", "AUTRE VILLE", 1)) {
		t.Error("must be recognised, whatever the town")
	}
	for name, other := range map[string]string{
		"no shop":          strings.Replace(whole, "CONTACT ", "", 1),
		"no header":        strings.Replace(whole, "QTE x P.U.", "", 1),
		"shop at the end":  strings.Replace(whole, "CONTACT VILLE IMAGINAIRE", "", 1) + "\nCONTACT VILLE IMAGINAIRE\n",
		"another document": "Facture\nCONTACT service client\n",
	} {
		if Recognises(other) {
			t.Errorf("%s: must not be recognised", name)
		}
	}
}
