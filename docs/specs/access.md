# Spec: Access and configuration

## Sign-in
- Sign-in goes through one OpenID provider, Cloudflare Access (ADR 0008): the browser goes
  there and comes back to `/auth/callback`, with a state and a PKCE verifier.
- At start, the endpoints and keys come from `<OIDC_ISSUER>/.well-known/openid-configuration`.
  The document must name `OIDC_ISSUER` as its issuer. Otherwise `serve` stops with a message
  naming `OIDC_ISSUER`.
- The user is read from the id_token: its signature is checked against the issuer's keys and
  its `iss` must be `OIDC_ISSUER`. Its `email` is used when `email_verified` is true or
  absent; `email_verified: false` gives no email, so the sign-in is refused.
- An existing account is found by its email, whatever provider created it.
- The name of the account is the `name` of the id_token, copied at each sign-in. Without one, the
  account keeps the name it had.
- Someone not in `ALLOWED_EMAILS` is refused (403) before a user record is created.

## Access
- Every route under `/api/placard` needs a signed-in user whose email is in `ALLOWED_EMAILS`:
  401 without a session, 403 for someone else.
- No collection can be reached through PocketBase's record API, except by a superuser.
- A session lasts 30 days, renewed when the app opens.
- Signing out forgets the session and the data in memory, in this browser only. The provider's own
  session stays: signing in again may not ask for anything.
- `/_/` is PocketBase's admin UI, with its own superuser account.

## Variables
| Variable | Default | Meaning |
|---|---|---|
| `ALLOWED_EMAILS` | required | Emails of the household, separated by commas |
| `OIDC_ISSUER` | required | Issuer of the OpenID provider, an https URL, without the `/.well-known/...` part |
| `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` | required | Client of the SaaS application (OIDC) of this instance |
| `IMAP_USER`, `IMAP_PASSWORD` | none | Mailbox and app password. Both or none: without them the scan is off |
| `IMAP_ADDRESS` | `imap.gmail.com:993` | IMAP server, over TLS |
| `IMAP_MAILBOX` | found by itself | Folder to read |
| `SCAN_CRON` | `7 * * * *` | When to collect the receipts (UTC). `off`: only from the app |
| `SCAN_MAX_DAYS` | none | Collect only the mails received in the last N days, a whole number above 0 |
| `ACCEPT_WITHOUT_DMARC` | `0` | `1`: accept the mails of a shop without DMARC verdict, when it signed them (ADR 0025). Used by `placard import` too |
| `DEMO` | off | `1`: password sign-in with invented data. Refused together with `OIDC_CLIENT_ID` |

- `serve` stops with a message naming the variable that is missing or wrong. `CHANGE_ME`
  counts as missing.

## Static files
- Every other path gives the web app. Files under `assets/` are cached for good, the others
  are checked each time.
