# ADR 0003: No secrets nor personal data in versioned files

Status: accepted (2026-12-23)

## Context
Agents tend to hard-code values "to make it work". A committed secret stays in the history
for good. Here, receipts are sensitive too: name, address, loyalty card, habits.

## Decision
- No credential in any tracked file. Secrets come from environment variables, `.env` locally
  (ignored by Git). `.env.example` lists every variable, with `CHANGE_ME` for secrets.
- A missing required variable stops the app at startup with a message naming it.
- No real mail or receipt in the repository, tests included. `*.eml` and `*.pdf` are ignored,
  except the invented ones in `testdata/`.
- The card slip attached to receipt mails is never read nor stored.
- gitleaks runs before each commit.

## If a secret is committed anyway
1. Revoke it and make a new one. This is the step that matters.
2. Replace the value with a variable.
3. Rewrite the history only if the repository was never shared.

## Consequences
- The Google secret is also written by PocketBase in its database: `pb_data` and its backups
  are as sensitive as `.env`.
