# ADR 0008: Sign in through Cloudflare Access, as an OpenID provider

Status: accepted (2026-12-23). Replaces the identity provider part of ADR 0005.

## Context
The household list already lives in Cloudflare Zero Trust: an Access group opens the home
automation to these emails. Placard kept a second copy of it, and talked to Google itself.
Placard's addresses are internal (test and prod on the local network), so it cannot sit
behind Cloudflare like the home automation does.

## Decision
- Cloudflare Access acts as Placard's OpenID provider: one SaaS application (OIDC) per
  instance, with a policy on the household group. Google stays Cloudflare's login method.
  Only the browser (redirect) and the server (token exchange) reach Cloudflare: the
  addresses stay internal.
- Placard knows a generic issuer: `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`.
  The endpoints and keys come from its discovery document, read at every start; when it
  cannot be read, Placard does not start.
- The user is read from the id_token, whose signature and issuer are checked. Cloudflare
  may leave out `email_verified`: then the `email` claim is trusted, the token being signed
  by our issuer, which got the email from Google. `email_verified: false` gives no email.
  This happens in the provider, before PocketBase looks for the account by its email, so
  an account created by Google sign-in is found again.
- `ALLOWED_EMAILS` stays, checked as in ADR 0005: Cloudflare's policy only acts at sign-in,
  and Placard's own sessions last 30 days.
- No groups: Cloudflare's `groups` claim holds the groups of the identity provider, never
  the Access groups, and Google accounts have none.
- The redirect to our own `/auth/callback`, PKCE and the refusal of `/api/oauth2-redirect`
  of ADR 0005 stay.

## Consequences
- Adding someone takes two steps: the Access group, and `ALLOWED_EMAILS` then a restart.
- Removing someone from the Access group stops new sign-ins at once; removing them from
  `ALLOWED_EMAILS` also ends their session, at the next restart.
- Placard needs Internet at start, for the discovery document.
- Another OpenID provider can replace Cloudflare without a change of code.
