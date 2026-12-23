// Package settings reads the configuration from environment variables (ADR 0003).
package settings

import (
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
)

// Settings is the configuration of the app.
type Settings struct {
	AllowedEmails      []string
	GoogleClientID     string
	GoogleClientSecret string
	IMAPAddress        string
	IMAPUser           string
	IMAPPassword       string
	IMAPMailbox        string
	ScanCron           string
	// Demo opens a password login and is refused together with Google.
	Demo bool
}

const placeholder = "CHANGE_ME"

// Load reads the settings with getenv (os.Getenv in production).
func Load(getenv func(string) string) (Settings, error) {
	get := func(name, fallback string) string {
		if v := strings.TrimSpace(getenv(name)); v != "" && v != placeholder {
			return v
		}
		return fallback
	}
	s := Settings{
		GoogleClientID:     get("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: get("GOOGLE_CLIENT_SECRET", ""),
		IMAPAddress:        get("IMAP_ADDRESS", "imap.gmail.com:993"),
		IMAPUser:           get("IMAP_USER", ""),
		// Google shows app passwords in groups of four, separated by spaces.
		IMAPPassword: strings.ReplaceAll(get("IMAP_PASSWORD", ""), " ", ""),
		IMAPMailbox:  get("IMAP_MAILBOX", ""),
		ScanCron:     get("SCAN_CRON", "7 * * * *"),
		Demo:         get("DEMO", "") == "1",
	}
	for _, raw := range strings.Split(get("ALLOWED_EMAILS", ""), ",") {
		if raw = strings.TrimSpace(raw); raw == "" {
			continue
		}
		address, err := mail.ParseAddress(raw)
		if err != nil {
			return s, fmt.Errorf("ALLOWED_EMAILS: %q is not an email address", raw)
		}
		s.AllowedEmails = append(s.AllowedEmails, strings.ToLower(address.Address))
	}
	if len(s.AllowedEmails) == 0 {
		return s, errors.New("ALLOWED_EMAILS is missing: nobody could sign in")
	}
	if s.Demo {
		if s.GoogleClientID != "" {
			return s, errors.New("DEMO=1 opens a password login: unset it, or unset GOOGLE_CLIENT_ID")
		}
		return s, nil
	}
	if s.GoogleClientID == "" {
		return s, errors.New("GOOGLE_CLIENT_ID is missing")
	}
	if s.GoogleClientSecret == "" {
		return s, errors.New("GOOGLE_CLIENT_SECRET is missing")
	}
	if (s.IMAPUser == "") != (s.IMAPPassword == "") {
		return s, errors.New("IMAP_USER and IMAP_PASSWORD go together: set both or none")
	}
	return s, nil
}

// HasMailbox tells whether the mail scan is configured.
func (s Settings) HasMailbox() bool { return s.IMAPUser != "" && s.IMAPPassword != "" }

// Allows tells whether this email may use the app.
func (s Settings) Allows(email string) bool {
	return email != "" && slices.Contains(s.AllowedEmails, strings.ToLower(email))
}
