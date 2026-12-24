# ADR 0017: Several shops, and receipts forwarded by the household

Status: accepted (2026-12-24). Amends ADR 0004.

## Context
Carrefour sends no mail: its receipts are downloaded as PDFs. ADR 0004 only accepts mails that the shop
sent and Gmail authenticated. A person can send the PDF to the mailbox already collected, but then
nothing proves that the shop issued it, and Gmail puts no `Authentication-Results` on a mail sent to
oneself.

## Decision
- The household sends receipts to its own mailbox with a tag, `<user>+tickets@<domain>`, derived from
  `IMAP_USER`. Only mails to this address are opened, so everything there is meant to be a receipt: what
  cannot be read is told, never skipped.
- The proof is about the person: an address of `ALLOWED_EMAILS`, and either the folder marked `\Sent`,
  where only the owner of the mailbox can put a mail, or `dmarc=pass`. A missing verdict proves nothing.
- A file given to `placard import` without verdict is trusted: whoever runs the command holds the
  database.
- The shop is recognised by the text of the PDF. One package per shop recognises and parses a text,
  without I/O; `receiptmail` does the rest for all.
- A receipt stores its retailer and its channel. The source of a product is computed from its receipts.

## Consequences
- Someone of the household could forge a receipt. They can already change everything else.
- One reader version for all shops: when it grows, the failed mails of every shop are read again.
- A new shop is a package and a line in `receiptmail`.
- Carrefour prints no department: its products are found under "Sans rayon", and families are suggested
  from the first word of their name.
- Rejected alternatives: opening every mail of the household that holds a PDF (private documents would be
  read); recognising a receipt by its file name (it changes with whoever sends it).
