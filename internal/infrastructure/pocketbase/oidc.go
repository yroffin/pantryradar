package pocketbase

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/tools/auth"
	"golang.org/x/oauth2"
)

// ProviderName is our OpenID provider: Cloudflare Access, or any issuer with a discovery
// document (ADR 0008).
const ProviderName = "sso"

func init() {
	auth.Providers[ProviderName] = func() auth.Provider { return &issuerProvider{OIDC: auth.NewOIDCProvider()} }
}

// Issuer is what Placard needs from an OpenID provider, read from its discovery document.
type Issuer struct {
	URL      string `json:"issuer"`
	AuthURL  string `json:"authorization_endpoint"`
	TokenURL string `json:"token_endpoint"`
	JWKSURL  string `json:"jwks_uri"`
}

// DiscoverIssuer reads <issuer>/.well-known/openid-configuration. The errors name
// OIDC_ISSUER, the setting to look at.
func DiscoverIssuer(ctx context.Context, client *http.Client, issuer string) (Issuer, error) {
	var found Issuer
	fail := func(format string, args ...any) (Issuer, error) {
		return found, fmt.Errorf("OIDC_ISSUER: "+format, args...)
	}
	address := strings.TrimSuffix(issuer, "/") + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return fail("%v", err)
	}
	res, err := client.Do(req)
	if err != nil {
		return fail("cannot read %s: %v", address, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fail("%s answered %s", address, res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(&found); err != nil {
		return fail("%s is not a discovery document: %v", address, err)
	}
	// OpenID Connect Discovery 1.0, section 4.3: the issuer must be the one asked for.
	if found.URL != issuer {
		return fail("the discovery document names the issuer %q", found.URL)
	}
	if found.AuthURL == "" || found.TokenURL == "" || found.JWKSURL == "" {
		return fail("the discovery document lacks an endpoint or the keys")
	}
	return found, nil
}

// issuerProvider is PocketBase's OIDC provider, reading the user from the id_token, whose
// signature and issuer it checks. Cloudflare may leave out email_verified: then the email
// of our own signed token is trusted, so that the account is found again by its email.
type issuerProvider struct {
	*auth.OIDC
}

func (p *issuerProvider) FetchAuthUser(token *oauth2.Token) (*auth.AuthUser, error) {
	user, err := p.OIDC.FetchAuthUser(token)
	if err != nil {
		return nil, err
	}
	if _, stated := user.RawUser["email_verified"]; !stated && user.Email == "" {
		user.Email, _ = user.RawUser["email"].(string)
	}
	return user, nil
}
