package fourgon

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

var paris = time.FixedZone("CET", 3600)

func text(t *testing.T) string {
	t.Helper()
	raw, err := os.ReadFile("testdata/invoice.txt")
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// The VAT is rounded line by line: by rate, the invoice would be one cent less.
func TestParseGivesWhatWasPaid(t *testing.T) {
	r, err := Parse(text(t), paris)
	if err != nil {
		t.Fatal(err)
	}
	if r.Number != "lefourgon-LF-2026-12-15-1000042" || r.TotalCents != 4043 || !r.PurchasedAt.Equal(time.Date(2026, 12, 15, 11, 0, 0, 0, time.UTC)) {
		t.Errorf("got %+v", r)
	}
	want := []domain.Line{
		{Label: "Jus de raisin [100cl] [Verger Exemple]", AmountCents: 1646, Quantity: 6},
		{Label: "Coquillettes [500g] [Le Fourgon]", AmountCents: 591, Quantity: 4},
		{Label: "Savon liquide - Nouvelle formule 25 lavages [50cl] [Marque Exemple]", AmountCents: 624, Quantity: 1},
		{Label: "Gourde 230 ml [Le Fourgon]", AmountCents: 106, Quantity: 1},
		{Label: "Limonade [75cl] - Bio [Marque Exemple]", AmountCents: 1076, Quantity: 6},
	}
	if !slices.Equal(r.Lines, want) {
		t.Errorf("got %+v", r.Lines)
	}
}

func TestParseRefusesWhatItDoesNotUnderstand(t *testing.T) {
	whole := text(t)
	for name, c := range map[string][3]string{
		"unknown line":          {"EAN : 0000000000017\n", "EAN : 0000000000017\nRemise fidélité\n", `unknown line "Remise fidélité"`},
		"amount under a label":  {"lavages [50cl]", "Remise 1,00 €", "unknown line"},
		"third line of a label": {"lavages [50cl]", "lavages\nencore", "unknown line"},
		"no code":               {"EAN : 0000000000017\n", "", "unknown line"},
		"no last code":          {"EAN : 0000000000048\n", "", "no code after the last product"},
		"other unit":            {"4 unités", "4 packs", "unknown line"},
		"negative line":         {"  1,40 €       5.5%         5,60 €", " -1,40 €       5.5%        -5,60 €", "unknown line"},
		"zero":                  {"1 unité       1,00 €       5.5%         1,00 €", "1 unité       0,00 €       5.5%         0,00 €", "is not"},
		"quantity and price":    {"6 unités       2,60", "5 unités       2,60", "5 x 2,60 is not 15,60, line"},
		"total without VAT":     {"37,60", "37,61", "lines add up to 3760 cents, the total says 3761"},
		"VAT of a rate":         {"1,79", "1,78", "VAT of 5.5% is 179 cents"},
		"base of a rate":        {"32,40", "32,41", "VAT of 5.5%"},
		"rate not used":         {"20%                       1,04", "10%                       1,04", "VAT of 20%"},
		"total VAT":             {"2,83", "2,84", "VAT of the lines is 283 cents"},
		"total with VAT":        {"40,43", "40,42", "lines add up to 4043 cents, the total says 4042"},
		"no total":              {"Total TTC", "Total", "articles or total not found"},
		"no number":             {"LF-2026-12-15", "2026", "number or date not found"},
		"no date":               {"Date d’émission", "", "number or date not found"},
		"unknown month":         {"15 déc.", "15 xyz.", "unknown month"},
		"impossible day":        {"15 déc.", "32 déc.", "no day 32"},
		"deposit":               {"Gourde 230 ml [Le Fourgon]", "Consigne caisse [Le Fourgon]", "deposits are not known yet, line"},
		"deposit returned":      {"EAN : 0000000000017\n", "EAN : 0000000000017\nRetour de CONSIGNES  -3,00 €\n", "deposits are not known yet, line"},
	} {
		t.Run(name, func(t *testing.T) {
			changed := strings.Replace(whole, c[0], c[1], 1)
			if changed == whole {
				t.Fatal("the fixture did not change")
			}
			if r, err := Parse(changed, paris); err == nil || !strings.Contains(err.Error(), c[2]) {
				t.Errorf("got %+v, %v, want %q", r, err, c[2])
			}
		})
	}
	head, tail, _ := strings.Cut(whole, "Jus de raisin")
	_, tail, _ = strings.Cut(tail, "0000000000048\n")
	if _, err := Parse(head+tail, paris); err == nil || err.Error() != "no article" {
		t.Errorf("got %v", err)
	}
}

func TestEveryMonthIsRead(t *testing.T) {
	for i, month := range []string{"janv.", "févr.", "mars", "avr.", "mai", "juin", "juil.", "août", "sept.", "oct.", "nov.", "décembre"} {
		r, err := Parse(strings.Replace(text(t), "déc.", month, 1), paris)
		if err != nil || r.PurchasedAt.Month() != time.Month(i+1) {
			t.Errorf("%s: got %v, %v", month, r.PurchasedAt, err)
		}
	}
}

func TestRecognises(t *testing.T) {
	whole := text(t)
	if !Recognises(whole) {
		t.Error("must be recognised")
	}
	for name, other := range map[string]string{
		"another company":  strings.ReplaceAll(whole, "LE FOURGON | SAS", "UN AUTRE | SAS"),
		"another document": strings.ReplaceAll(whole, "Prix u. HT", "Prix"),
	} {
		if Recognises(other) {
			t.Errorf("%s: must not be recognised", name)
		}
	}
}
