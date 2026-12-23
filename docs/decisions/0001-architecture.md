# ADR 0001: One Go binary built on PocketBase

Status: accepted (2026-12-23)

## Context
The app follows what a household buys, estimates what is left at home and prepares the next
drive order. It needs a database, Google sign-in, business rules, a scan of mails and a
mobile web app, for a few people, on a home server.

## Decision
- PocketBase is the database, and an instance is dedicated to this app. It is used as a Go
  library: our rules, our routes and the scan run in the same process.
- The web app only calls our routes, under `/api/placard`. The rules of every collection
  stay closed, so PocketBase's record API gives nothing.
- The receipts sent by mail feed the database. Once imported, the mail is not needed.
- What can be computed (rhythms, levels, trends) is computed on each request, never stored.
- The React app is embedded in the binary: one origin, no CORS, and a front that always
  matches its back.
- No AI and no model API.

## Consequences
- One container and one folder to back up (`pb_data`).
- Real transactions, Google sign-in, cron and an admin UI come for free.
- Our release cycle is tied to PocketBase's, which is still in 0.x (see AGENTS.md).
- A bug of ours takes the database down with it: acceptable for a dedicated instance.
- Use cases load the whole history in memory. A household makes a few thousand lines a
  year; this must be reviewed if a request ever gets slow.
- Rejected alternatives: a gateway in front of a separate PocketBase (sign-in, transactions
  and cron to rebuild); rules in the web app (not testable, not trustworthy); Rust (no
  PocketBase library).
