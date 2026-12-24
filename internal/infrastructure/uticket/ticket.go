// Package uticket reads the text of the till receipts of "Magasins U". No I/O.
package uticket

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

var (
	article = regexp.MustCompile(`^(\S.*?)\s{2,}(-?\d+,\d{2}) €\s+(\d+)\s*$`)
	units   = regexp.MustCompile(`^\s+(\d+) x\s+(\d+,\d{2}) EUR`)
	weight  = regexp.MustCompile(`^\s+(\d+),(\d{3}) kg x\s+\d+,\d{2}\s+€/kg`)
	total   = regexp.MustCompile(`(?m)^TOTAL \[(\d+)\] Articles?\s+(-?\d+,\d{2}) €`)
	count   = regexp.MustCompile(`(?m)^Nombre de lignes d'article (\d+)`)
	footer  = regexp.MustCompile(`(\d\d)/(\d\d)/(\d\d) (\d\d:\d\d:\d\d) (\d+)\s+(\d+)\s+\d+\s+(\d+)`)
)

const saleMark = "*** VENTE ***"

// Recognises tells whether this text is a receipt of Magasins U.
func Recognises(text string) bool {
	return strings.Contains(text, saleMark) && count.MatchString(text)
}

// Parse reads the text of a receipt, as laid out by `pdftotext -layout`. Any line it does
// not know and any total that does not match is an error: a missing receipt shows in
// mail_import, a wrong one would silently bend the rhythms.
func Parse(text string, loc *time.Location) (domain.Receipt, error) {
	var r domain.Receipt
	text = strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\r", "", "\f", "").Replace(text)
	_, body, found := strings.Cut(text, saleMark)
	if !found {
		return r, errors.New("this receipt is not a sale")
	}
	body, _, found = strings.Cut(body, "Nombre de lignes")
	if !found {
		return r, errors.New("number of lines not found")
	}

	department := ""
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		switch m := []string(nil); {
		case trimmed == "" || trimmed == "Pesée manuelle":
		case match(article, line, &m):
			r.Lines = append(r.Lines, domain.Line{Department: department, Label: m[1], AmountCents: cents(m[2]), Quantity: 1})
		case match(units, line, &m) && len(r.Lines) > 0:
			r.Lines[len(r.Lines)-1].Quantity = number(m[1])
		case match(weight, line, &m) && len(r.Lines) > 0:
			r.Lines[len(r.Lines)-1].WeightGrams = number(m[1])*1000 + number(m[2])
		case line[0] != ' ':
			department = trimmed
		default:
			return r, fmt.Errorf("unknown line %q", trimmed)
		}
	}

	t, n, f := total.FindStringSubmatch(text), count.FindStringSubmatch(text), footer.FindStringSubmatch(text)
	if t == nil || n == nil || f == nil {
		return r, errors.New("total or footer not found")
	}
	r.TotalCents = cents(t[2])
	sum, pieces := 0, 0
	for _, l := range r.Lines {
		sum += l.AmountCents
		pieces += l.Quantity
	}
	if sum != r.TotalCents {
		return r, fmt.Errorf("lines add up to %d cents, the total says %d", sum, r.TotalCents)
	}
	if len(r.Lines) != number(n[1]) || pieces != number(t[1]) {
		return r, fmt.Errorf("read %d lines and %d pieces, the receipt says %s and %s", len(r.Lines), pieces, n[1], t[1])
	}

	at, err := time.ParseInLocation("02/01/06 15:04:05", fmt.Sprintf("%s/%s/%s %s", f[1], f[2], f[3], f[4]), loc)
	if err != nil {
		return r, fmt.Errorf("date of the receipt: %w", err)
	}
	r.PurchasedAt, r.Store = at, f[5]
	r.Number = fmt.Sprintf("%s-%s-%s-%s", f[5], at.Format("20060102"), f[6], f[7])
	return r, nil
}

func match(re *regexp.Regexp, line string, m *[]string) bool {
	*m = re.FindStringSubmatch(line)
	return *m != nil
}

// number reads digits already checked by a regular expression.
func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func cents(s string) int { return number(strings.Replace(s, ",", "", 1)) }
