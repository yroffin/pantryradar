package receiptmail

import (
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"

	"github.com/yroffin/placard/internal/domain"
)

const verdictHeader = "Authentication-Results"

// signedOnly begins the reason of a mail that AcceptWithoutDMARC accepts.
const signedOnly = "signed by the shop, but without dmarc verdict"

var errUnchecked = errors.New("the mail was not checked by Gmail")

// verdict is what Gmail found out about a sender: "pass", "fail"... "none" is a missing result.
type verdict struct {
	dmarc string
	// dkim is the signature by the domain of the sender: any other proves nothing about it.
	dkim string
	spf  string
}

func (v verdict) String() string {
	return fmt.Sprintf("dmarc=%s, dkim=%s, spf=%s", v.dmarc, v.dkim, v.spf)
}

// signedWithoutDMARC tells that the only thing missing is the DMARC verdict: Gmail gives none
// when the domain publishes no policy.
func (v verdict) signedWithoutDMARC() bool { return v.dmarc == "none" && v.dkim == "pass" }

// verdictOf trusts the verdict of Gmail only: anyone can write any From, and a forged
// receipt would become a purchase. Gmail puts its header above those of the sender.
func verdictOf(h mail.Header, sender string) (verdict, error) {
	v := verdict{dmarc: "none", dkim: "none", spf: "none"}
	server, results, _ := strings.Cut(h.Get(verdictHeader), ";")
	if strings.TrimSpace(server) != "mx.google.com" {
		return v, errUnchecked
	}
	domainOf := sender[strings.LastIndex(sender, "@")+1:]
	for _, result := range strings.Split(results, ";") {
		fields := strings.Fields(result)
		if len(fields) == 0 {
			continue
		}
		method, found, _ := strings.Cut(fields[0], "=")
		switch method {
		case "dmarc":
			v.dmarc = found
			if found == "pass" && !strings.EqualFold(fields[len(fields)-1], "header.from="+domainOf) {
				v.dmarc = "other" // another domain
			}
		case "dkim":
			if v.dkim != "pass" && signedBy(fields, domainOf) {
				v.dkim = found
			}
		case "spf":
			v.spf = found
		}
	}
	return v, nil
}

// signedBy tells whether a DKIM result is about a signature of this very domain.
func signedBy(fields []string, domainOf string) bool {
	return slices.ContainsFunc(fields, func(f string) bool {
		identity, ok := strings.CutPrefix(f, "header.i=")
		return ok && strings.EqualFold(identity[strings.LastIndex(identity, "@")+1:], domainOf)
	})
}

func authenticated(h mail.Header, sender string) error {
	v, err := verdictOf(h, sender)
	if err != nil || v.dmarc == "pass" {
		return err
	}
	return fmt.Errorf("the sender is not authenticated (%s)", v)
}

// fromShop checks a mail of a shop. withoutDMARC accepts its signature alone when Gmail gave no
// DMARC verdict (ADR 0025).
func fromShop(h mail.Header, sender string, withoutDMARC bool) error {
	if v, err := verdictOf(h, sender); err == nil && v.signedWithoutDMARC() {
		if withoutDMARC {
			return nil
		}
		return fmt.Errorf("%s (%s)", signedOnly, v)
	}
	return authenticated(h, sender)
}

// forwarder checks a mail of the household. Gmail gives no verdict on a mail sent to oneself:
// its folder is the proof (ADR 0017). Without folder, a file without verdict is trusted, as the
// operator chose it.
func forwarder(m domain.Mail, h mail.Header, from string) error {
	if m.Sent || m.File && len(h[verdictHeader]) == 0 {
		return nil
	}
	return authenticated(h, from)
}
