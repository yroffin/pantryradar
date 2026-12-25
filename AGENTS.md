# Rules

This file is the single source of rules for every coding agent (Claude Code, opencode,
Copilot...). CLAUDE.md only imports it.

## Before coding
- Read the docs/specs/ files of the domain concerned and the current file in docs/changes/.
- If a request contradicts a spec or an ADR, say so and wait for my answer.
- Ask your questions before implementing if an acceptance criterion is ambiguous.

## While coding
- Only do what the current change asks for, nothing more.
- Every acceptance criterion gives at least one test.

## After coding
- Update docs/specs/ to reflect the actual behaviour, together with the code, so both
  land in the same commit.
- Specs describe what the system does, not its history.
- New technical decision -> new ADR in docs/decisions/.
- Version (ADR 0024): `VERSION` holds MAJOR.MINOR, the patch counts the commits by itself. Judge
  the impact of the change, edit `VERSION` in the same commit if needed, and tell me the choice
  and why. The highest that applies:
  - major (`2.0`): deploying needs an action (a new required setting), the previous image can no
    longer run on the data, or a feature is removed;
  - minor (`1.1`): the household can do something new (a screen, a shop, an action), or the
    schema grows and the previous image still runs;
  - otherwise leave `VERSION` alone, even for a `feat` that improves what exists.
- Run `make check`. Do not hand work back until it passes.

## Git
- Never commit, push, create or switch branches, open a PR, or rewrite history: I do
  it. Leave changes in the working tree and tell me what is ready to commit.
- When you tell me what is ready to commit, always add a proposed commit message in a
  code block, ready to paste:
  - Conventional Commits with a gitmoji: `<type>(<scope>): :<gitmoji>: <summary>`
    (e.g. `feat(pantry): :sparkles: ...`, `fix(receipts): :bug: ...`,
    `docs(specs): :memo: ...`); summary in English, imperative, lowercase, no period.
  - Body: one line naming the change (`Change 0002.`) and what it brings, then one
    bullet per notable point (domain, application, infrastructure, web, ADR, specs, tests).
  - End with the attribution trailer the agent is configured to add, if any.
  - Remind me to delete the file in docs/changes/ before committing.
- Read-only git commands (status, diff, log) are fine.

## Product rules (ADR 0001)
- Code, identifiers, collections, comments and docs are in English. Texts on screen are
  in French, all of them in web/src/i18n.ts.
- PocketBase is the source of truth. A mail is an input, never a place to look things up.
- A receipt is never edited. It is only replaced whole, by a new reading, after someone
  invalidated it (ADR 0012) or asked to read them all again (ADR 0018). A name is fixed in
  `product` or `item`, not there.
- Whatever counts purchases uses `Receipts.List`, which leaves the invalidated ones out.
- Rhythms, stock levels and trends are computed from receipts and signals. Never store them.
- An import is all or nothing, happens once per receipt number, and a mail that cannot be
  read shows in `mail_import`: never guess, never skip silently.
- The app calls no AI and no model API.
- No fake precision: under three purchases, say that the rhythm is not known.

## Stack and conventions
- One Go binary: PocketBase used as a library, our routes under /api/placard, the built
  React app embedded, the collection of mails in the background (cron job or button).
- Layers under internal/ (ADR 0002), checked by internal/architecture:
  - `domain/`: entities, rules, ports. Standard library only, no I/O.
  - `application/`: use cases. Imports `domain` only. Tested with the in-memory fakes of
    fakes_test.go.
  - `infrastructure/`: `pocketbase` (storage, sign-in), `mail` (IMAP, .eml files),
    `needs` (vocabulary of the families, ADR 0026, and reference layout of a shop, ADR 0028),
    `receiptmail` (sender, attachments, choice of the shop), `uticket`, `carrefour` and `fourgon`
    (text of their receipts, no I/O), `httpapi` (routes, static files), `settings`,
    `clock`, `demo`.
  - `main.go`: composition root, the only place that builds adapters.
- A route reads the request, calls one use case and shapes the answer.
- Amounts are integer cents, weights integer grams, rhythms calendar days in Europe/Paris.
- Collections: receipt, receipt_line, mail_import, item (a family), product, aisle, label, stock_signal,
  list_entry, scan_run.
  Their API rules stay nil: the web app only talks to /api/placard.
- A released migration is never edited: a schema change is a new file in migrations/.
- web/: React, TypeScript strict, Tailwind (font and colours in src/theme.css, ADR 0022), react-query for every
  request, Motion only to answer a gesture (the opening screen is the exception,
  ADR 0019). No text outside i18n.ts, no colour outside theme.css, and
  each one in both themes.

### Secrets (ADR 0003)
- Never write a password, key, token or connection string with credentials in a
  file, even for a test or an example.
- Use an environment variable and add its name to .env.example with the value CHANGE_ME.
- Never use a real receipt or a real mail as a fixture: they hold a name, an address, a
  loyalty card and habits. Invent one, like testdata/ticket.txt.
- Never bypass the gitleaks pre-commit hook. A false positive goes into the allowlist of
  `.gitleaks.toml`, never a whole file.

## Known pitfalls
- PocketBase left GitHub in October 2026. The module is
  `ganigeorgiev.com/pocketbase/pocketbase`. `github.com/pocketbase/pocketbase` is frozen at
  v0.40.6: most examples, and probably your memory, still use it. Never import it.
- PocketBase is in 0.x: a minor version may break us. Updating it is a change of its own.
  v0.43 removed the `...WithContext` methods and `e.Context`.
- Check the installed API (`go doc ganigeorgiev.com/pocketbase/pocketbase/core App`), do not
  rely on memory.
- Never register `/api/oauth2-redirect` at the OpenID provider (ADR 0005).
- The service worker must ignore /api/ and /_/ (`navigateFallbackDenylist`), or sign-in and
  the admin UI answer with the app's index.html.
- `go run` turns PocketBase's dev mode on and prints every SQL query: use `make`.
- `pdftotext` (poppler-utils) must be installed; the parser relies on `-layout`.
- web/dist/ must exist for Go to compile: it holds a .gitkeep, and the build puts it back.
