# ADR 0005: Google sign-in by redirect, open to a list of emails

Status: accepted (2026-12-23). Identity provider replaced by ADR 0008: Cloudflare Access.

## Context
PocketBase offers an "all in one" flow: a popup, and a realtime message to the page. Popups
are unreliable in installed web apps on iPhone, and a security notice of December 2026
describes an account takeover on apps whose allowed redirect URL is `/api/oauth2-redirect`.

## Decision
- The browser goes to Google and comes back to our page `/auth/callback`, with a state and a
  PKCE verifier kept by this browser only.
- `/api/oauth2-redirect` is never registered at Google.
- Google says who someone is; `ALLOWED_EMAILS` says who may enter. The list is checked before
  a user record is created, at each session renewal and on each request.
- Password sign-in is off. The demo (`DEMO=1`) turns it on and refuses to start with Google.
- Settings are applied at each start: they win over the admin UI.

## Consequences
- Removing an email takes effect at the next restart.
- Everyone in the list shares one household.
