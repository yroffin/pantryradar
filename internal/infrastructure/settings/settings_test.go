package settings

import (
	"strings"
	"testing"
)

const issuer = "https://team.example.com/cdn-cgi/access/sso/oidc/id"

func env(pairs ...string) func(string) string {
	m := map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		m[pairs[i]] = pairs[i+1]
	}
	return func(k string) string { return m[k] }
}

func TestLoad(t *testing.T) {
	s, err := Load(env("ALLOWED_EMAILS", "Ann@Example.com, bob@example.com", "OIDC_ISSUER", issuer,
		"OIDC_CLIENT_ID", "id", "OIDC_CLIENT_SECRET", "dummy", "IMAP_USER", "ann@example.com", "IMAP_PASSWORD", "aaaa bbbb"))
	if err != nil {
		t.Fatal(err)
	}
	if !s.Allows("ann@example.com") || !s.Allows("BOB@example.com") || s.Allows("eve@example.com") || s.Allows("") {
		t.Errorf("allowed emails: %v", s.AllowedEmails)
	}
	if s.OIDCIssuer != issuer || s.OIDCClientID != "id" || s.OIDCClientSecret != "dummy" {
		t.Errorf("oidc settings: %+v", s)
	}
	if !s.HasMailbox() || s.IMAPPassword != "aaaabbbb" || s.IMAPAddress != "imap.gmail.com:993" {
		t.Error("mailbox settings")
	}
}

func TestLoadNamesTheMissingVariable(t *testing.T) {
	for want, get := range map[string]func(string) string{
		"ALLOWED_EMAILS":                         env(),
		"OIDC_ISSUER":                            env("ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", "CHANGE_ME", "OIDC_CLIENT_ID", "id"),
		`OIDC_ISSUER: "http://team.example.com"`: env("ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", "http://team.example.com"),
		"OIDC_CLIENT_ID":                         env("ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", issuer),
		"OIDC_CLIENT_SECRET":                     env("ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", issuer, "OIDC_CLIENT_ID", "id"),
		"IMAP_PASSWORD": env("ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", issuer, "OIDC_CLIENT_ID", "id",
			"OIDC_CLIENT_SECRET", "dummy", "IMAP_USER", "a@example.com"),
		"DEMO": env("ALLOWED_EMAILS", "a@example.com", "OIDC_CLIENT_ID", "id", "DEMO", "1"),
	} {
		if _, err := Load(get); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want an error naming %s, got %v", want, err)
		}
	}
}

func TestLoadTheCollectionSettings(t *testing.T) {
	load := func(pairs ...string) (Settings, error) {
		return Load(env(append([]string{"ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", issuer,
			"OIDC_CLIENT_ID", "id", "OIDC_CLIENT_SECRET", "dummy"}, pairs...)...))
	}
	if s, err := load(); err != nil || s.ScanMaxDays != 0 || s.ScanCron != "7 * * * *" {
		t.Errorf("defaults: %+v, %v", s, err)
	}
	if s, err := load("SCAN_MAX_DAYS", "90", "SCAN_CRON", "off"); err != nil || s.ScanMaxDays != 90 || s.ScanCron != "" {
		t.Errorf("got %+v, %v", s, err)
	}
	for _, bad := range []string{"0", "-1", "abc"} {
		if _, err := load("SCAN_MAX_DAYS", bad); err == nil || !strings.Contains(err.Error(), "SCAN_MAX_DAYS") {
			t.Errorf("%s: got %v", bad, err)
		}
	}
}

func TestMailsWithoutDMARCAreAcceptedOnDemand(t *testing.T) {
	for raw, want := range map[string]bool{"": false, "0": false, "CHANGE_ME": false, "1": true} {
		get := env("ACCEPT_WITHOUT_DMARC", raw, "ALLOWED_EMAILS", "a@example.com", "OIDC_ISSUER", issuer,
			"OIDC_CLIENT_ID", "id", "OIDC_CLIENT_SECRET", "dummy")
		for name, read := range map[string]func(func(string) string) (Settings, error){"serve": Load, "import": Household} {
			if s, err := read(get); err != nil || s.AcceptWithoutDMARC != want {
				t.Errorf("%s, %q: got %v, %v", name, raw, s.AcceptWithoutDMARC, err)
			}
			if _, err := read(env("ACCEPT_WITHOUT_DMARC", "yes", "ALLOWED_EMAILS", "a@example.com")); err == nil || !strings.Contains(err.Error(), "ACCEPT_WITHOUT_DMARC") {
				t.Errorf("%s: a wrong value gives %v", name, err)
			}
		}
	}
}

func TestForwardAddress(t *testing.T) {
	for user, want := range map[string]string{"ann@example.com": "ann+tickets@example.com", "ann": "", "": "", "@example.com": ""} {
		if got := (Settings{IMAPUser: user}).ForwardAddress(); got != want {
			t.Errorf("%q: got %q, want %q", user, got, want)
		}
	}
}

func TestHouseholdNeedsNothingElse(t *testing.T) {
	if s, err := Household(env("ALLOWED_EMAILS", "Ann@example.com")); err != nil || !s.Allows("ann@example.com") {
		t.Errorf("got %+v, %v", s, err)
	}
	if s, err := Household(env()); err != nil || s.Allows("ann@example.com") {
		t.Errorf("got %+v, %v", s, err)
	}
	if _, err := Household(env("ALLOWED_EMAILS", "nobody")); err == nil {
		t.Error("must be refused")
	}
}
