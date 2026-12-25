# ADR 0027: Files uploaded in two steps

Status: accepted (2026-12-25). Completes ADR 0004, ADR 0012 and ADR 0017.

## Context
Purchases only came by mail. Le Fourgon gives invoices to download, and a mail to oneself for each is a detour. A
file has no sender to authenticate, and one chosen by mistake would count in the rhythms at once. The invoices of
Le Fourgon print prices without VAT, while the app counts what was paid.

## Decision
- Someone signed in gives files in the app: the session stands for the sender, the content for the shop.
- Two steps. The analysis recognises the format, reads and compares, and writes nothing. The loading receives the
  files again, reads them again and writes: what is stored is what the server read, never what the browser says.
- The server keeps no file between the two steps: nothing to clean, no trace of what was not loaded.
- A format is a parser without I/O, as the shops of ADR 0017, in the list the mails use. Le Fourgon is not read from mails.
- The upload is a channel, `upload`. It shares the lock and the history of the collections.
- The amount of a line of Le Fourgon is its total plus its VAT, rounded to the cent line by line. The sums must give every
  printed total: VAT of each rate, total VAT, total with VAT.

## Consequences
- Files travel twice: 20 files of 5 MB at most.
- A receipt that became known, or a reader that changed, between the two steps is told at the end of the loading.
- On three real invoices, rounding line by line gives the printed totals; rounding by rate does not. An invoice
  computed otherwise is refused rather than corrected.
- An invoice with deposits is refused until a real one is seen.
- Rejected: drafts stored between the steps (to expire and to clean); loading at once and invalidating the mistakes (they
  would count meanwhile); a question about the format (the content tells it); prices without VAT (spending and prices
  could not be compared between shops).
