package pocketbase

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"

	"github.com/yroffin/placard/internal/infrastructure/settings"
)

// UsersCollection holds the people who may sign in.
const UsersCollection = "users"

// sessionSeconds is 30 days, renewed each time the app opens. Access is checked on every
// request anyway (httpapi).
const sessionSeconds = 30 * 24 * 3600

// ConfigureAuth applies the settings to the users collection: Google only, or a
// password in demo mode. It runs at every start, so the settings always win over what
// was changed in the admin UI.
func ConfigureAuth(app core.App, s settings.Settings) error {
	users, err := app.FindCollectionByNameOrId(UsersCollection)
	if err != nil {
		return err
	}
	users.ListRule, users.ViewRule, users.UpdateRule, users.DeleteRule = nil, nil, nil, nil
	// Records are only created by the first Google sign-in, after GuardSignIn.
	users.CreateRule = types.Pointer(`@request.context = "oauth2"`)
	users.PasswordAuth.Enabled = s.Demo
	users.OTP.Enabled = false
	// No mail server is configured, so no "new location" alert can be sent.
	users.AuthAlert.Enabled = false
	users.AuthToken.Duration = sessionSeconds
	users.MFA.Enabled = false
	users.OAuth2.Enabled = !s.Demo
	users.OAuth2.Providers = nil
	if !s.Demo {
		users.OAuth2.Providers = []core.OAuth2ProviderConfig{{
			Name: "google", ClientId: s.GoogleClientID, ClientSecret: s.GoogleClientSecret,
		}}
	}
	return app.Save(users)
}

// GuardSignIn refuses the accounts that are not in ALLOWED_EMAILS. Google says who
// someone is, not whether they belong to the household.
func GuardSignIn(app core.App, s settings.Settings) {
	// Before the record is created: a stranger leaves no trace in the database.
	app.OnRecordAuthWithOAuth2Request(UsersCollection).BindFunc(func(e *core.RecordAuthWithOAuth2RequestEvent) error {
		if e.OAuth2User == nil || !s.Allows(e.OAuth2User.Email) {
			return e.ForbiddenError("This account is not allowed.", nil)
		}
		return e.Next()
	})
	// Whatever the way in, token refresh included.
	app.OnRecordAuthRequest(UsersCollection).BindFunc(func(e *core.RecordAuthRequestEvent) error {
		if !s.Allows(e.Record.Email()) {
			return e.ForbiddenError("This account is not allowed.", nil)
		}
		return e.Next()
	})
}
