package pocketbase

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/placard/internal/infrastructure/settings"
)

// fakeIssuer plays Cloudflare Access: discovery document, keys, and a token endpoint that
// answers any code with an id_token holding claims, signed with signer.
type fakeIssuer struct {
	*httptest.Server
	key, signer *rsa.PrivateKey
	issuer      string // the issuer named by the discovery document and the token
	claims      map[string]any
}

func newFakeIssuer(t *testing.T) *fakeIssuer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	must(t, err)
	f := &fakeIssuer{key: key, signer: key}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"issuer": f.issuer, "authorization_endpoint": f.URL + "/authorize",
			"token_endpoint": f.URL + "/token", "jwks_uri": f.URL + "/keys"})
	})
	mux.HandleFunc("GET /keys", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"keys": []map[string]string{{"kty": "RSA", "kid": "k1", "use": "sig", "alg": "RS256",
			"n": b64(f.key.N.Bytes()), "e": b64(big.NewInt(int64(f.key.E)).Bytes())}}})
	})
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"access_token": "at", "token_type": "Bearer", "expires_in": 3600, "id_token": f.idToken(t)})
	})
	f.Server = httptest.NewServer(mux)
	f.issuer = f.URL
	t.Cleanup(f.Close)
	return f
}

func (f *fakeIssuer) idToken(t *testing.T) string {
	now := time.Now().Unix()
	claims := map[string]any{"iss": f.issuer, "aud": "id", "sub": "u1", "iat": now, "exp": now + 300}
	for k, v := range f.claims {
		claims[k] = v
	}
	header, err := json.Marshal(map[string]string{"alg": "RS256", "kid": "k1", "typ": "JWT"})
	must(t, err)
	payload, err := json.Marshal(claims)
	must(t, err)
	signed := b64(header) + "." + b64(payload)
	digest := sha256.Sum256([]byte(signed))
	signature, err := rsa.SignPKCS1v15(rand.Reader, f.signer, crypto.SHA256, digest[:])
	must(t, err)
	return signed + "." + b64(signature)
}

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func TestDiscoverIssuer(t *testing.T) {
	f := newFakeIssuer(t)
	found, err := DiscoverIssuer(t.Context(), http.DefaultClient, f.URL+"/")
	if err == nil {
		t.Errorf("a trailing slash names another issuer, got %+v", found)
	}
	found, err = DiscoverIssuer(t.Context(), http.DefaultClient, f.URL)
	must(t, err)
	if found.URL != f.URL || found.AuthURL != f.URL+"/authorize" || found.TokenURL != f.URL+"/token" || found.JWKSURL != f.URL+"/keys" {
		t.Errorf("discovered %+v", found)
	}
}

func TestDiscoverIssuerNamesTheSetting(t *testing.T) {
	f := newFakeIssuer(t)
	f.issuer = "https://someone.else"
	for name, issuer := range map[string]string{
		"another issuer": f.URL,
		"no document":    f.URL + "/nothing",
		"unreachable":    "http://127.0.0.1:1",
	} {
		if _, err := DiscoverIssuer(t.Context(), http.DefaultClient, issuer); err == nil || !strings.HasPrefix(err.Error(), "OIDC_ISSUER: ") {
			t.Errorf("%s: want an error naming OIDC_ISSUER, got %v", name, err)
		}
	}
}

// signIn plays the end of the sign-in against PocketBase's route, with the production
// settings, and checks the users left in the database.
func signIn(t *testing.T, f *fakeIssuer, status int, wantUsers ...string) {
	t.Helper()
	s := settings.Settings{AllowedEmails: []string{"ann@example.com"}, OIDCIssuer: f.URL, OIDCClientID: "id", OIDCClientSecret: "dummy"}
	(&tests.ApiScenario{
		Name: "sign in", Method: http.MethodPost, URL: "/api/collections/users/auth-with-oauth2",
		Body:           strings.NewReader(`{"provider":"sso","code":"c","codeVerifier":"v","redirectURL":"https://pantry.example/auth/callback"}`),
		Headers:        map[string]string{"Content-Type": "application/json"},
		ExpectedStatus: status, ExpectedContent: []string{`"`},
		TestAppFactory: func(tb testing.TB) *tests.TestApp {
			app, err := tests.NewTestApp(tb.TempDir())
			if err != nil {
				tb.Fatal(err)
			}
			// Ann signed in with Google before this change.
			users, err := app.FindCollectionByNameOrId(UsersCollection)
			if err != nil {
				tb.Fatal(err)
			}
			ann := core.NewRecord(users)
			ann.Id = "annannannannann"
			ann.SetEmail("ann@example.com")
			ann.SetRandomPassword()
			if err := app.Save(ann); err != nil {
				tb.Fatal(err)
			}
			issuer, err := DiscoverIssuer(tb.Context(), http.DefaultClient, f.URL)
			if err != nil {
				tb.Fatal(err)
			}
			GuardSignIn(app, s)
			FollowName(app)
			if err := ConfigureAuth(app, s, issuer); err != nil {
				tb.Fatal(err)
			}
			return app
		},
		AfterTestFunc: func(tb testing.TB, app *tests.TestApp, _ *http.Response) {
			records, err := app.FindAllRecords(UsersCollection)
			if err != nil {
				tb.Fatal(err)
			}
			var got []string
			for _, r := range records {
				got = append(got, strings.TrimSpace(r.Id+" "+r.Email()+" "+r.GetString("name")))
			}
			if strings.Join(got, ",") != strings.Join(wantUsers, ",") {
				tb.Errorf("users %v, want %v", got, wantUsers)
			}
		},
	}).Test(t)
}

const annRecord = "annannannannann ann@example.com"

func TestSignInFindsTheGoogleAccountAgainWithoutEmailVerified(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "ann@example.com"}
	signIn(t, f, http.StatusOK, annRecord)
}

func TestSignInWithAVerifiedEmail(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "ann@example.com", "email_verified": true}
	signIn(t, f, http.StatusOK, annRecord)
}

func TestSignInFollowsTheNameOfTheIssuer(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "ann@example.com", "name": "Ann Example"}
	signIn(t, f, http.StatusOK, annRecord+" Ann Example")
}

func TestSignInRefusesAnUnverifiedEmail(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "ann@example.com", "email_verified": false}
	signIn(t, f, http.StatusForbidden, annRecord)
}

func TestSignInRefusesAStrangerWithoutARecord(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "eve@example.com"}
	signIn(t, f, http.StatusForbidden, annRecord)
}

func TestSignInRefusesAForgedToken(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "ann@example.com"}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	must(t, err)
	f.signer = other
	signIn(t, f, http.StatusBadRequest, annRecord)
}

func TestSignInRefusesATokenOfAnotherIssuer(t *testing.T) {
	f := newFakeIssuer(t)
	f.claims = map[string]any{"email": "ann@example.com", "iss": "https://someone.else"}
	signIn(t, f, http.StatusBadRequest, annRecord)
}
