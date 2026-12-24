package uticket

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

func TestRecognises(t *testing.T) {
	if !Recognises(text(t)) || Recognises("*** VENTE ***") || Recognises("CONTACT VILLE") {
		t.Error("the mark of a sale and the number of lines are both needed")
	}
}
