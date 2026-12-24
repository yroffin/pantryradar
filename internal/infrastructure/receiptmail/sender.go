package receiptmail

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/yroffin/placard/internal/domain"
)

const verdictHeader = "Authentication-Results"

// authenticated trusts the verdict of Gmail only: anyone can write any From, and a forged
// receipt would become a purchase. Gmail puts its header above those of the sender.
func authenticated(h mail.Header, sender string) error {
	server, results, _ := strings.Cut(h.Get(verdictHeader), ";")
	if strings.TrimSpace(server) != "mx.google.com" {
		return errors.New("the mail was not checked by Gmail")
	}
	domainOf := "header.from=" + sender[strings.LastIndex(sender, "@")+1:]
	for _, result := range strings.Split(results, ";") {
		fields := strings.Fields(result)
		if len(fields) > 1 && fields[0] == "dmarc=pass" && strings.EqualFold(fields[len(fields)-1], domainOf) {
			return nil
		}
	}
	return errors.New("the sender is not authenticated (dmarc)")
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
