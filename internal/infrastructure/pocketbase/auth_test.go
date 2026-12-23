package pocketbase

import (
	"net/http"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/auth"

	"github.com/yroffin/placard/internal/infrastructure/settings"
)

var google = settings.Settings{AllowedEmails: []string{"ann@example.com"}, GoogleClientID: "id", GoogleClientSecret: "dummy"}

func TestConfigureAuthOpensGoogleOnly(t *testing.T) {
	app := newApp(t)
	must(t, ConfigureAuth(app, google))
	must(t, ConfigureAuth(app, google)) // every start
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	must(t, err)
	if users.PasswordAuth.Enabled || users.OTP.Enabled || !users.OAuth2.Enabled || len(users.OAuth2.Providers) != 1 {
		t.Errorf("password %v, otp %v, google %v", users.PasswordAuth.Enabled, users.OTP.Enabled, users.OAuth2.Enabled)
	}
	if users.ListRule != nil || users.UpdateRule != nil {
		t.Error("the users must not be reachable through the record API")
	}
}

func TestStrangersAreRefusedBeforeTheirRecordExists(t *testing.T) {
	app := newApp(t)
	GuardSignIn(app, google)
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
