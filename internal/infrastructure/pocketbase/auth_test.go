package pocketbase

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/auth"

	"github.com/yroffin/placard/internal/infrastructure/settings"
)

var household = settings.Settings{AllowedEmails: []string{"ann@example.com"},
	OIDCIssuer: "https://team.example.com", OIDCClientID: "id", OIDCClientSecret: "dummy"}

var issuer = Issuer{URL: "https://team.example.com", AuthURL: "https://team.example.com/authorize",
	TokenURL: "https://team.example.com/token", JWKSURL: "https://team.example.com/keys"}

func TestConfigureAuthOpensTheIssuerOnly(t *testing.T) {
	app := newApp(t)
	must(t, ConfigureAuth(app, household, issuer))
	must(t, ConfigureAuth(app, household, issuer)) // every start
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	must(t, err)
	if users.PasswordAuth.Enabled || users.OTP.Enabled || !users.OAuth2.Enabled || len(users.OAuth2.Providers) != 1 {
		t.Fatalf("password %v, otp %v, oauth2 %v", users.PasswordAuth.Enabled, users.OTP.Enabled, users.OAuth2.Enabled)
	}
	p := users.OAuth2.Providers[0]
	if p.Name != ProviderName || p.AuthURL != issuer.AuthURL || p.TokenURL != issuer.TokenURL || p.UserInfoURL != "" ||
		p.Extra["jwksURL"] != issuer.JWKSURL {
		t.Errorf("provider %+v", p)
	}
	if users.ListRule != nil || users.UpdateRule != nil {
		t.Error("the users must not be reachable through the record API")
	}
}

func TestStrangersAreRefusedBeforeTheirRecordExists(t *testing.T) {
	app := newApp(t)
	GuardSignIn(app, household)
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	must(t, err)
	signIn := func(email string) bool {
		reached := false
		event := &core.RecordAuthWithOAuth2RequestEvent{RequestEvent: &core.RequestEvent{App: app},
			OAuth2User: &auth.AuthUser{Email: email}}
		event.Collection = users
		event.Request = &http.Request{}
		_ = app.OnRecordAuthWithOAuth2Request().Trigger(event, func(*core.RecordAuthWithOAuth2RequestEvent) error {
			reached = true
			return nil
		})
		return reached
	}
	if !signIn("Ann@example.com") {
		t.Error("the household must be let in")
	}
	if signIn("eve@example.com") || signIn("") {
		t.Error("a stranger must be refused")
	}
}
