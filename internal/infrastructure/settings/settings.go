// Package settings reads the configuration from environment variables (ADR 0003).
package settings

import (
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// Settings is the configuration of the app.
type Settings struct {
	AllowedEmails []string
	// OIDCIssuer is the OpenID provider (Cloudflare Access), found by its discovery document.
	OIDCIssuer       string
	OIDCClientID     string
	OIDCClientSecret string
	IMAPAddress      string
	IMAPUser         string
	IMAPPassword     string
	IMAPMailbox      string
	// ScanCron is empty when the scheduled collection is off.
	ScanCron string
	// ScanMaxDays limits the age of the mails collected. 0: no limit.
	ScanMaxDays int
	// AcceptWithoutDMARC accepts the mails of a shop that Gmail gave no DMARC verdict, when the shop signed them.
	AcceptWithoutDMARC bool
	// Demo opens a password login and is refused together with OIDC.
	Demo bool
}

const placeholder = "CHANGE_ME"

func value(getenv func(string) string, name, fallback string) string {
	if v := strings.TrimSpace(getenv(name)); v != "" && v != placeholder {
		return v
	}
	return fallback
}

// Household reads who may send receipts, for the commands that need nothing else. ALLOWED_EMAILS
// may be empty.
func Household(getenv func(string) string) (Settings, error) {
	accept, err := withoutDMARC(getenv)
	if err != nil {
		return Settings{}, err
	}
	emails, err := addresses(value(getenv, "ALLOWED_EMAILS", ""))
	return Settings{AllowedEmails: emails, AcceptWithoutDMARC: accept}, err
}

// withoutDMARC refuses anything but 0 and 1: a check must not be lifted, nor kept, by a typing error.
func withoutDMARC(getenv func(string) string) (bool, error) {
	raw := value(getenv, "ACCEPT_WITHOUT_DMARC", "0")
	if raw != "0" && raw != "1" {
		return false, fmt.Errorf("ACCEPT_WITHOUT_DMARC: %q is neither 0 nor 1", raw)
	}
	return raw == "1", nil
}

func addresses(list string) ([]string, error) {
	var out []string
	for _, raw := range strings.Split(list, ",") {
		if raw = strings.TrimSpace(raw); raw == "" {
			continue
		}
		address, err := mail.ParseAddress(raw)
		if err != nil {
			return nil, fmt.Errorf("ALLOWED_EMAILS: %q is not an email address", raw)
		}
		out = append(out, strings.ToLower(address.Address))
	}
	return out, nil
}

// Load reads the settings with getenv (os.Getenv in production).
func Load(getenv func(string) string) (Settings, error) {
	get := func(name, fallback string) string { return value(getenv, name, fallback) }
	s := Settings{
		OIDCIssuer:       get("OIDC_ISSUER", ""),
		OIDCClientID:     get("OIDC_CLIENT_ID", ""),
		OIDCClientSecret: get("OIDC_CLIENT_SECRET", ""),
		IMAPAddress:      get("IMAP_ADDRESS", "imap.gmail.com:993"),
		IMAPUser:         get("IMAP_USER", ""),
		// Google shows app passwords in groups of four, separated by spaces.
		IMAPPassword: strings.ReplaceAll(get("IMAP_PASSWORD", ""), " ", ""),
		IMAPMailbox:  get("IMAP_MAILBOX", ""),
		ScanCron:     get("SCAN_CRON", "7 * * * *"),
		Demo:         get("DEMO", "") == "1",
	}
	if s.ScanCron == "off" {
		s.ScanCron = ""
	}
	if raw := get("SCAN_MAX_DAYS", ""); raw != "" {
		days, err := strconv.Atoi(raw)
		if err != nil || days < 1 {
			return s, fmt.Errorf("SCAN_MAX_DAYS: %q is not a number of days above 0", raw)
		}
		s.ScanMaxDays = days
	}
	accept, err := withoutDMARC(getenv)
	if err != nil {
		return s, err
	}
	s.AcceptWithoutDMARC = accept
	emails, err := addresses(get("ALLOWED_EMAILS", ""))
	if err != nil {
		return s, err
	}
	s.AllowedEmails = emails
	if len(s.AllowedEmails) == 0 {
		return s, errors.New("ALLOWED_EMAILS is missing: nobody could sign in")
	}
	if s.Demo {
		if s.OIDCClientID != "" {
			return s, errors.New("DEMO=1 opens a password login: unset it, or unset OIDC_CLIENT_ID")
		}
		return s, nil
	}
	if s.OIDCIssuer == "" {
		return s, errors.New("OIDC_ISSUER is missing")
	}
	if issuer, err := url.Parse(s.OIDCIssuer); err != nil || issuer.Scheme != "https" || issuer.Host == "" {
		return s, fmt.Errorf("OIDC_ISSUER: %q is not an https URL", s.OIDCIssuer)
	}
	if s.OIDCClientID == "" {
		return s, errors.New("OIDC_CLIENT_ID is missing")
	}
	if s.OIDCClientSecret == "" {
		return s, errors.New("OIDC_CLIENT_SECRET is missing")
	}
	if (s.IMAPUser == "") != (s.IMAPPassword == "") {
		return s, errors.New("IMAP_USER and IMAP_PASSWORD go together: set both or none")
	}
	return s, nil
}

// HasMailbox tells whether the mail scan is configured.
func (s Settings) HasMailbox() bool { return s.IMAPUser != "" && s.IMAPPassword != "" }

// ForwardAddress is where the household sends the receipts of the shops that send no mail:
// the mailbox itself, with a tag. It is empty when IMAP_USER is not an address.
func (s Settings) ForwardAddress() string {
	at := strings.LastIndex(s.IMAPUser, "@")
	if at < 1 {
		return ""
	}
	return s.IMAPUser[:at] + "+tickets" + s.IMAPUser[at:]
}

// Allows tells whether this email may use the app.
func (s Settings) Allows(email string) bool {
	return email != "" && slices.Contains(s.AllowedEmails, strings.ToLower(email))
}
