# ADR 0012: Keep the sources of each reading, and read again by invalidation

Status: accepted (2026-12-24). Completes ADR 0004. Amended by ADR 0018.

## Context
The parser may refuse a receipt, or misread one that still adds up. Nothing was kept of a
refused mail, and a receipt could never be corrected.

## Decision
- Each reading keeps its sources, above all when it fails: PDF, extracted text, mail.
- The attachments of the stored mail are chosen by a list of what is kept (texts and the
  receipt), not of what is removed: the card slip under a new name must not get in.
- The identity of a receipt stays its number: store, date, till, ticket.
- Someone invalidates a badly read receipt; the next collection reads it again. A receipt is
  replaced whole or not at all, never edited.
- The new reading starts from the stored PDF: the mail may be deleted, or older than
  `SCAN_MAX_DAYS`.
- Version 2 of the reader reads nothing more than version 1. It makes the mails that failed
  before this change be read once more, to get their sources.

## Consequences
- The same reader gives the same result: fix the parser, then invalidate. Invalidated too
  early, a receipt is valid again after the next collection, with the same mistake.
- Mails hold a name, an address and a loyalty card: the database is more sensitive, and grows
  by about the size of each mail (ADR 0003, ADR 0011).
- The PDF of a read receipt is stored twice, with the receipt and with its mail: a receipt
  must not depend on its mail.
