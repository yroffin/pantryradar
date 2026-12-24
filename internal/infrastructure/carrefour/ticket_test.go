package carrefour

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

var paris = time.FixedZone("CET", 3600)

func text(t *testing.T) string { return textOf(t, "ticket") }

func textOf(t *testing.T, name string) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name + ".txt")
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
	if r.Number != "carrefour-0001-20261218-2-34" || r.Store != "0001" || r.Banner != domain.BannerContact || r.TotalCents != 933 || len(r.Lines) != 3 {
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
	if _, err := Parse(strings.Replace(text(t), "CONTACT", "CITY", 1), paris); err == nil {
		t.Error("an unknown shop must be refused")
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
		"other banner":     strings.Replace(whole, "CONTACT ", "CITY ", 1),
		"no header":        strings.Replace(whole, "QTE x P.U.", "", 1),
		"shop at the end":  strings.Replace(whole, "CONTACT VILLE IMAGINAIRE", "", 1) + "\nCONTACT VILLE IMAGINAIRE\n",
		"another document": "Facture\nCONTACT service client\n",
	} {
		if Recognises(other) {
			t.Errorf("%s: must not be recognised", name)
		}
	}
}

func TestParseMarket(t *testing.T) {
	whole := textOf(t, "market")
	r, err := Parse(whole, paris)
	if err != nil || !Recognises(whole) {
		t.Fatalf("got %v", err)
	}
	if r.Number != "carrefour-0002-20261030-3-3125" || r.Store != "0002" || r.Banner != domain.BannerMarket || r.TotalCents != 868 ||
		!r.PurchasedAt.Equal(time.Date(2026, 10, 30, 12, 8, 0, 0, time.UTC)) {
		t.Errorf("got %+v", r)
	}
	want := []domain.Line{
		{Label: "375G CHOCOLAT IMAG", AmountCents: 490, Quantity: 1},
		{Label: "1.75L COLA ZERO", AmountCents: 189, Quantity: 1},
		{Label: "1.75L COLA ZERO", AmountCents: 189, Quantity: 1},
	}
	if !slices.Equal(r.Lines, want) {
		t.Errorf("got %+v", r.Lines)
	}
}

func TestParseExpress(t *testing.T) {
	whole := textOf(t, "express")
	r, err := Parse(whole, paris)
	if err != nil || !Recognises(whole) {
		t.Fatalf("got %v", err)
	}
	if r.Number != "carrefour-0003-20261203-1-56" || r.Banner != domain.BannerExpress || r.TotalCents != 611 {
		t.Errorf("got %+v", r)
	}
	want := []domain.Line{
		{Label: "180G PATES IMAGINE", AmountCents: 333, Quantity: 1},
		{Label: "CLEMENTINE KG", AmountCents: 278, Quantity: 1, WeightGrams: 435},
	}
	if !slices.Equal(r.Lines, want) {
		t.Errorf("got %+v", r.Lines)
	}
}

func TestWeights(t *testing.T) {
	const weight = "0.435kg x 6.40€/kg"
	whole := textOf(t, "express")
	first := strings.Index(whole, "20.0%")
	for name, c := range map[string]struct{ text, reason string }{
		"no article":      {whole[:first] + weight + "\n" + whole[first:], "weight without article"},
		"second weight":   {strings.Replace(whole, weight, weight+"\n"+weight, 1), "second weight"},
		"zero":            {strings.Replace(whole, "0.435kg", "0.000kg", 1), "no weight"},
		"two articles":    {strings.Replace(whole, "1 x 2.78", "2 x 1.39", 1), "weight of 2 articles"},
		"too much":        {strings.Replace(whole, "0.435kg", "0.436kg", 1), "weight x price is not 278 cents"},
		"too little":      {strings.Replace(whole, "0.435kg", "0.432kg", 1), "weight x price is not 278 cents"},
		"one cent, above": {strings.Replace(whole, weight, "0.279kg x 10.00€/kg", 1), ""},
		"one cent, below": {strings.Replace(whole, weight, "0.277kg x 10.00€/kg", 1), ""},
	} {
		t.Run(name, func(t *testing.T) {
			if c.text == whole {
				t.Fatal("the fixture did not change")
			}
			_, err := Parse(c.text, paris)
			if c.reason == "" {
				if err != nil {
					t.Errorf("must be read, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), c.reason) || !strings.Contains(err.Error(), "€/kg") {
				t.Errorf("got %v, want %q and the line", err, c.reason)
			}
		})
	}
}
