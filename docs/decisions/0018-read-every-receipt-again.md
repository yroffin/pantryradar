# ADR 0018: Read every receipt again, without a purge

Status: accepted (2026-12-24). Amends ADR 0012.

## Context
When the reader learns something, the receipts already there keep their old reading. ADR 0012 only reads a
receipt again once someone invalidated it, one by one. Deleting everything to import the mails again was
considered.

## Decision
- The household may ask to read every receipt again. A collection does it, from the stored PDFs, before the
  new mails.
- No receipt is invalidated for that. Each one counts as it is until its new reading replaces it, whole.
- A receipt that cannot be read again stays as it was, with the reason. It is not tried again by itself.

## Consequences
- Whatever stops the collection, the pantry is never empty and no receipt is lost.
- A valid receipt may have a reason of failure: "invalidated" and "could not be read again" are two things.
- It needs the mailbox, like any collection, even though the PDFs are stored.
- Rejected alternatives: a purge (receipts whose mail was deleted, or is older than `SCAN_MAX_DAYS`, would be
  lost, and the pantry empty meanwhile); invalidating everything (nothing would count if the mailbox did not
  answer).
