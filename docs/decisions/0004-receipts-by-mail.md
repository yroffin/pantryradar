# ADR 0004: Receipts come from the till mails, read over IMAP

Status: accepted (2026-12-23). Amended by ADR 0017 and ADR 0025.

## Context
Magasins U sends a mail for each purchase, drive orders included, with the till receipt as a
PDF holding real text. The older "Confirmation de commande" mails say what was ordered, not
what was delivered.

## Decision
- Only the till receipts are imported: what was paid for is what is at home.
- The mailbox is read over IMAP with an app password, opened read-only. Gmail's API would
  need an OAuth consent whose tokens expire after 7 days while the project is in test mode.
- A mail is accepted when Gmail authenticated its sender (`dmarc=pass` for
  `eticket.cooperative-u.fr`, in the topmost `Authentication-Results` header).
- `pdftotext -layout` gives the text and a plain parser reads it. The sum of the lines, their
  number and the number of pieces must match the receipt, else the import fails.
- The receipt number (store, date, till, ticket) is unique: a mail read twice changes nothing.
- The schema lives in Go migrations. A released migration is never edited.
- `ReceiptReader.Version` grows when the parser learns something; failed mails are then read
  again. The PDF of each receipt is kept.

## Consequences
- An app password opens the whole mailbox: it stays on the server.
- A change of format by the shop stops the imports, visibly. Discounts and returns are not
  known yet and will show as failures (see docs/changes/).
- Purchases without a mailed receipt are unknown, unless someone says "Acheté ailleurs".
