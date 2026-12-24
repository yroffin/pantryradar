// Package carrefour reads the text of the till receipts of Carrefour. No I/O.
package carrefour

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

const price = `(\d{1,6}\.\d{2})`

// One line each: a space never stands for the end of a line.
var (
	// store is the name printed at the top: the banner, then a town.
	store    = regexp.MustCompile(`(?m)^[ ]*(CONTACT|MARKET|EXPRESS) \S.*$`)
	header   = regexp.MustCompile(`(?m)^[ ]*TVA[ ]+Produit[ ]+QTE x P\.U\.[ ]+Montant €[ ]*$`)
	article  = regexp.MustCompile(`^[ ]*\d{1,2}\.\d{1,2}%[ ]+(\S.*?)[ ]+(\d{1,4}) x ` + price + `[ ]+` + price + `[ ]*$`)
	weight   = regexp.MustCompile(`^[ ]*(\d{1,4})\.(\d{3})[ ]*kg x ` + price + `[ ]*€/kg[ ]*$`)
	total    = regexp.MustCompile(`(?m)^[ ]*Total à payer[ ]+` + price + `[ ]*€[ ]*$`)
	payment  = regexp.MustCompile(`(?m)^[ ]*\S.*?[ ]{2,}` + price + `[ ]*€[ ]*$`)
	printed  = regexp.MustCompile(`(?m)^[ ]*(\d\d)/(\d\d)/(\d{4}) à (\d\d)h(\d\d)[ ]*$`)
	footer   = regexp.MustCompile(`(?m)^[ ]*(\d\d)\.(\d\d)\.(\d\d)[ ]+(\d\d):(\d\d)[ ]+(\d+)[ ]+(\d+)[ ]+(\d+)[ ]+\d+[ ]*$`)
	paidMark = "Payé par"
)

var banners = map[string]domain.Banner{
	"CONTACT": domain.BannerContact,
	"MARKET":  domain.BannerMarket,
	"EXPRESS": domain.BannerExpress,
}

func clean(text string) string {
	return strings.NewReplacer("\u00a0", " ", "\u202f", " ", "\t", " ", "\r", "", "\f", "").Replace(text)
}

// Recognises tells whether this text is a receipt of Carrefour: the name of the shop, then
// the header of the articles.
func Recognises(text string) bool {
	text = clean(text)
	at := header.FindStringIndex(text)
	return at != nil && store.MatchString(text[:at[0]])
}

// Parse reads the text of a receipt, as laid out by `pdftotext -layout`. Any line it does not
// know among the articles, and any amount that does not match, is an error.
func Parse(text string, loc *time.Location) (domain.Receipt, error) {
	var r domain.Receipt
	text = clean(text)
	top, end := header.FindStringIndex(text), total.FindStringSubmatchIndex(text)
	if top == nil || end == nil || end[0] < top[1] {
		return r, errors.New("articles or total not found")
	}
	name := store.FindStringSubmatch(text[:top[0]])
	if name == nil {
		return r, errors.New("name of the shop not found")
	}
	r.Banner = banners[name[1]]
	r.TotalCents = cents(text[end[2]:end[3]])

	sum := 0
	for _, line := range strings.Split(text[top[1]:end[0]], "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if w := weight.FindStringSubmatch(line); w != nil {
			if err := weigh(r.Lines, number(w[1])*1000+number(w[2]), cents(w[3])); err != nil {
				return r, fmt.Errorf("%w, line %q", err, strings.TrimSpace(line))
			}
			continue
		}
		m := article.FindStringSubmatch(line)
		if m == nil {
			return r, fmt.Errorf("unknown line %q", strings.TrimSpace(line))
		}
		// The layout may add spaces inside a label: it must be the same on every receipt.
		l := domain.Line{Label: strings.Join(strings.Fields(m[1]), " "), Quantity: number(m[2]), AmountCents: cents(m[4])}
		if l.Quantity < 1 || l.Quantity*cents(m[3]) != l.AmountCents {
			return r, fmt.Errorf("%s x %s is not %s, line %q", m[2], m[3], m[4], strings.TrimSpace(line))
		}
		r.Lines = append(r.Lines, l)
		sum += l.AmountCents
	}
	if len(r.Lines) == 0 {
		return r, errors.New("no article")
	}
	if sum != r.TotalCents {
		return r, fmt.Errorf("lines add up to %d cents, the total says %d", sum, r.TotalCents)
	}

	_, paid, found := strings.Cut(text[end[1]:], paidMark)
	if !found {
		return r, errors.New("payments not found")
	}
	sum = 0
	for _, m := range payment.FindAllStringSubmatch(paid, -1) {
		sum += cents(m[1])
	}
	if sum != r.TotalCents {
		return r, fmt.Errorf("payments add up to %d cents, the total says %d", sum, r.TotalCents)
	}

	p, f := printed.FindStringSubmatch(text[:top[0]]), footer.FindStringSubmatch(paid)
	if p == nil || f == nil {
		return r, errors.New("date or last line not found")
	}
	last := fmt.Sprintf("%s/%s/20%s %s:%s", f[1], f[2], f[3], f[4], f[5])
	if first := fmt.Sprintf("%s/%s/%s %s:%s", p[1], p[2], p[3], p[4], p[5]); first != last {
		return r, fmt.Errorf("two dates: %s and %s", first, last)
	}
	at, err := time.ParseInLocation("02/01/2006 15:04", last, loc)
	if err != nil {
		return r, fmt.Errorf("date of the receipt: %w", err)
	}
	r.PurchasedAt, r.Store = at, f[6]
	r.Number = fmt.Sprintf("carrefour-%s-%s-%s-%s", f[6], at.Format("20060102"), f[7], f[8])
	return r, nil
}

// weigh gives its weight to the last article read. The amount printed stays: it may be one cent away
// from weight x price, as we do not know how the till rounds.
func weigh(lines []domain.Line, grams, perKilo int) error {
	if len(lines) == 0 {
		return errors.New("weight without article")
	}
	last := &lines[len(lines)-1]
	switch gap := grams*perKilo - last.AmountCents*1000; {
	case last.WeightGrams > 0:
		return errors.New("second weight of one article")
	case grams == 0:
		return errors.New("no weight")
	case last.Quantity != 1:
		return fmt.Errorf("weight of %d articles", last.Quantity)
	case gap > 1000 || gap < -1000:
		return fmt.Errorf("weight x price is not %d cents", last.AmountCents)
	}
	last.WeightGrams = grams
	return nil
}

// number reads digits already checked by a regular expression.
func number(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func cents(s string) int { return number(strings.Replace(s, ".", "", 1)) }
