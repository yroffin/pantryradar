# ADR 0011: Develop on the real data

Status: accepted (2026-12-24). Replaces the demo data part of ADR 0009.

## Context
The demo has no mailbox: the collection, the formats of the receipts and the sorting of labels
can only be checked on real mails.

## Decision
- `make dev` reads `.env`: real sign-in, real mailbox, opened read-only (ADR 0004).
- Its database is `dev_data/`, ignored by Git, kept from one start to the next and separate from
  the one of `make run`.
- By default it collects only on demand (`SCAN_CRON=off`) and within 90 days (`SCAN_MAX_DAYS=90`):
  enough for most rhythms, which need three purchases.

## Consequences
- `make dev` needs a filled `.env`, and Internet at each reload (ADR 0008).
- `dev_data/` holds personal data: never share it, never use it as a fixture (ADR 0003).
- A migration edited after it was applied is not replayed: delete `dev_data/` and collect again.
- `make demo` stays, to try the app without any setting.
