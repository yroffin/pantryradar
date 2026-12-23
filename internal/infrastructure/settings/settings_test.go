package settings

import (
	"strings"
	"testing"
)

func env(pairs ...string) func(string) string {
	m := map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		m[pairs[i]] = pairs[i+1]
	}
	return func(k string) string { return m[k] }
}

func TestLoad(t *testing.T) {
	s, err := Load(env("ALLOWED_EMAILS", "Ann@Example.com, bob@example.com", "GOOGLE_CLIENT_ID", "id",
		"GOOGLE_CLIENT_SECRET", "dummy", "IMAP_USER", "ann@example.com", "IMAP_PASSWORD", "aaaa bbbb"))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Allows("ann@example.com") || !s.Allows("BOB@example.com") || s.Allows("eve@example.com") || s.Allows("") {
		t.Errorf("allowed emails: %v", s.AllowedEmails)
	}
	if !s.HasMailbox() || s.IMAPPassword != "aaaabbbb" || s.IMAPAddress != "imap.gmail.com:993" {
		t.Error("mailbox settings")
	}
}

func TestLoadNamesTheMissingVariable(t *testing.T) {
	for want, get := range map[string]func(string) string{
		"ALLOWED_EMAILS":       env(),
		"GOOGLE_CLIENT_ID":     env("ALLOWED_EMAILS", "a@example.com", "GOOGLE_CLIENT_ID", "CHANGE_ME"),
		"GOOGLE_CLIENT_SECRET": env("ALLOWED_EMAILS", "a@example.com", "GOOGLE_CLIENT_ID", "id"),
		"IMAP_PASSWORD": env("ALLOWED_EMAILS", "a@example.com", "GOOGLE_CLIENT_ID", "id",
			"GOOGLE_CLIENT_SECRET", "dummy", "IMAP_USER", "a@example.com"),
		"DEMO": env("ALLOWED_EMAILS", "a@example.com", "GOOGLE_CLIENT_ID", "id", "DEMO", "1"),
	} {
		if _, err := Load(get); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error naming %s, got %v", want, err)
		}
	}
}
