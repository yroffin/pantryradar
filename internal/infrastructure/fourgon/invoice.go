// Package fourgon reads the text of the invoices of Le Fourgon. No I/O.
package fourgon

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

const (
	amount = `(\d{1,3}(?: ?\d{3})*,\d{2}) €`
	rate   = `(\d{1,2}(?:[.,]\d{1,2})?) ?%`
)

// One line each: a space never stands for the end of a line.
var (
	company = "LE FOURGON | SAS"
	header  = regexp.MustCompile(`(?m)^[ ]*Produits[ ]+Qté[ ]+Prix u\. HT[ ]+TVA \(%\)[ ]+Total HT[ ]*$`)
	footer  = regexp.MustCompile(`(?m)^[ ]*LE FOURGON \| SAS.*$`)
	taxes   = regexp.MustCompile(`(?m)^[ ]*Détails TVA\b`)
	article = regexp.MustCompile(`^[ ]*(\S.*?)[ ]+(\d{1,4}) unités?[ ]+` + amount + `[ ]+` + rate + `[ ]+` + amount + `[ ]*$`)
	// code ends an article: its EAN, or a dash when it has none.
	code = regexp.MustCompile(`^[ ]*(?:EAN[ ]*:[ ]*\d+|-)[ ]*$`)
	// money is never in the second line of a label.
	money    = regexp.MustCompile(`€|\d,\d{2}\b`)
	deposit  = regexp.MustCompile(`(?i)consign`)
	byRate   = regexp.MustCompile(`(?m)^[ ]*` + rate + `[ ]+` + amount + `[ ]+` + amount)
	totalHT  = regexp.MustCompile(`(?m)Total HT[ ]+` + amount + `[ ]*$`)
	totalVAT = regexp.MustCompile(`(?m)Total TVA[ ]+` + amount + `[ ]*$`)
	totalTTC = regexp.MustCompile(`(?m)Total TTC[ ]+` + amount + `[ ]*$`)
	number   = regexp.MustCompile(`(?m)^[ ]*Numéro[ ]+(LF-\d{4}-\d{2}-\d{2}-\d+)\b`)
	issued   = regexp.MustCompile(`(?m)^[ ]*Date d.émission[ ]+(\d{1,2}) (\p{L}+)\.? (\d{4})\b`)
)

// months are the beginnings of their names, cut or not on the invoices.
var months = []string{"janv", "févr", "mars", "avr", "mai", "juin", "juil", "août", "sept", "oct", "nov", "déc"}

func clean(text string) string {
	return strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\t", " ", "\r", "", "\f", "").Replace(text)
}

// Recognises tells whether this text is an invoice of Le Fourgon: the name of the company, and the header of
// the products.
func Recognises(text string) bool {
	text = clean(text)
	return strings.Contains(text, company) && header.MatchString(text)
}

// taxed is what the lines of one rate add up to, in cents.
type taxed struct{ base, vat int }

// Parse reads the text of an invoice, as laid out by `pdftotext -layout`. Prices are printed without VAT: the
// amounts returned have it, as paid. Any line it does not know among the products, and any amount that does
// not match, is an error.
func Parse(text string, loc *time.Location) (domain.Receipt, error) {
	var r domain.Receipt
	text = clean(text)
	top, end := header.FindStringIndex(text), taxes.FindStringIndex(text)
	if top == nil || end == nil || end[0] < top[1] {
		return r, errors.New("articles or total not found")
	}
	n, d := number.FindStringSubmatch(text[:top[0]]), issued.FindStringSubmatch(text[:top[0]])
	if n == nil || d == nil {
		return r, errors.New("number or date not found")
	}
	at, err := day(d[1], d[2], d[3], loc)
	if err != nil {
		return r, err
	}
	r.Number, r.PurchasedAt = "lefourgon-"+n[1], at

	lines, sums, err := articles(text[top[1]:end[0]])
	if err != nil {
		return domain.Receipt{}, err
	}
	r.Lines = lines
	if r.TotalCents, err = check(text[end[0]:], sums); err != nil {
		return domain.Receipt{}, err
	}
	return r, nil
}

// day is at noon: an invoice has no time, and noon is the same day everywhere it is shown.
func day(d, month, year string, loc *time.Location) (time.Time, error) {
	m := slices.IndexFunc(months, func(name string) bool { return strings.HasPrefix(strings.ToLower(month), name) })
	if m < 0 {
		return time.Time{}, fmt.Errorf("date of the receipt: unknown month %q", month)
	}
	at := time.Date(digits(year), time.Month(m+1), digits(d), 12, 0, 0, 0, loc)
	if at.Day() != digits(d) {
		return time.Time{}, fmt.Errorf("date of the receipt: no day %s in this month", d)
	}
	return at, nil
}

// articles reads the products, over the pages, and what they add up to by rate.
func articles(text string) ([]domain.Line, map[int]taxed, error) {
	var out []domain.Line
	sums := map[int]taxed{}
	open, wrapped := false, false // an article waits for its code; its label went on once
	text = footer.ReplaceAllString(header.ReplaceAllString(text, ""), "")
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.Join(strings.Fields(line), " ")
		m := article.FindStringSubmatch(line)
		switch {
		case trimmed == "":
		case deposit.MatchString(line):
			return nil, nil, fmt.Errorf("deposits are not known yet, line %q", trimmed)
		case open && code.MatchString(line):
			open = false
		case open && !wrapped && m == nil && !money.MatchString(line):
			out[len(out)-1].Label += " " + trimmed
			wrapped = true
		case open || m == nil:
			return nil, nil, fmt.Errorf("unknown line %q", trimmed)
		default:
			quantity, price, base, points := digits(m[2]), cents(m[3]), cents(m[5]), rateOf(m[4])
			if base == 0 || quantity*price != base {
				return nil, nil, fmt.Errorf("%s x %s is not %s, line %q", m[2], m[3], m[5], trimmed)
			}
			// Rounded line by line, as the invoice does: by rate, the total may be some cents away.
			vat := (base*points + 5000) / 10000
			sums[points] = taxed{sums[points].base + base, sums[points].vat + vat}
			out = append(out, domain.Line{Label: strings.Join(strings.Fields(m[1]), " "), Quantity: quantity, AmountCents: base + vat})
			open, wrapped = true, false
		}
	}
	if len(out) == 0 {
		return nil, nil, errors.New("no article")
	}
	if open {
		return nil, nil, fmt.Errorf("no code after the last product, line %q", out[len(out)-1].Label)
	}
	return out, sums, nil
}

// check compares the lines with every sum printed, and returns the total paid.
func check(text string, sums map[int]taxed) (int, error) {
	printed := map[int]taxed{}
	for _, m := range byRate.FindAllStringSubmatch(text, -1) {
		printed[rateOf(m[1])] = taxed{base: cents(m[3]), vat: cents(m[2])}
	}
	ht, vat, ttc := totalHT.FindStringSubmatch(text), totalVAT.FindStringSubmatch(text), totalTTC.FindStringSubmatch(text)
	if ht == nil || vat == nil || ttc == nil || len(printed) == 0 {
		return 0, errors.New("articles or total not found")
	}
	var all taxed
	for _, s := range sums {
		all.base, all.vat = all.base+s.base, all.vat+s.vat
	}
	if all.base != cents(ht[1]) {
		return 0, fmt.Errorf("lines add up to %d cents, the total says %d", all.base, cents(ht[1]))
	}
	for _, points := range slices.Sorted(maps.Keys(sums)) {
		if sums[points] != printed[points] {
			return 0, fmt.Errorf("VAT of %g%% is %d cents on %d, the invoice says %d on %d", float64(points)/100,
				sums[points].vat, sums[points].base, printed[points].vat, printed[points].base)
		}
	}
	if len(printed) != len(sums) || all.vat != cents(vat[1]) {
		return 0, fmt.Errorf("VAT of the lines is %d cents, the invoice says %d", all.vat, cents(vat[1]))
	}
	if total := all.base + all.vat; total != cents(ttc[1]) {
		return 0, fmt.Errorf("lines add up to %d cents, the total says %d", total, cents(ttc[1]))
	}
	return cents(ttc[1]), nil
}

// digits reads what a regular expression already checked.
func digits(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func cents(s string) int { return digits(strings.NewReplacer(" ", "", ",", "").Replace(s)) }

// rateOf reads a rate in hundredths of a percent: 5.5 is 550.
func rateOf(s string) int {
	whole, part, _ := strings.Cut(strings.Replace(s, ",", ".", 1), ".")
	return digits(whole)*100 + digits((part + "00")[:2])
}
