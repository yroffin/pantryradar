# ADR 0020: Sign out of this browser only

Status: accepted (2026-12-24). Completes ADR 0008.

## Context
A session lasts 30 days and nothing on screen ended it. Cloudflare Access keeps its own session,
shared with the other applications of the household.

## Decision
- Signing out drops the token and the data in memory of this browser. No route is called, so it also
  works without the server.
- The session at the provider is left alone: ending it would sign people out of the home automation
  too, and Placard only knows a generic issuer.
- The name shown is the `name` claim, copied at each sign-in, as PocketBase only copies it when it
  creates the account.

## Consequences
- After signing out, "Se connecter" may sign the same person in again without a question. On a shared
  device, or to change account, the Cloudflare session must be ended too.
- The token dropped is not revoked: a copy of it would work until it expires. Removing the email from
  `ALLOWED_EMAILS` and restarting cuts it off.
