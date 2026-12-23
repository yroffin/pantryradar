# Change 0006: See, check and read again every receipt

## Goal
From Administration, see all the receipts at a glance, open any of them with everything that
was captured, check it against its source, and have it read again when the reader was wrong.

Specs concerned: `ui.md`, `receipts.md`.

## Identity of a receipt
- The business key stays the receipt number: `<store>-<date>-<till>-<ticket>`. It holds the
  date and is unique in the database.
- A valid receipt is never imported again: another mail or file with the same key changes
  nothing and counts as "already known".

## What is stored
- For each mail read, successfully or not: the PDF, the text extracted from it (exactly what
  the parser received), and the mail. A failed reading keeps whatever was obtained before
  the failure: these are the ones to debug.
- The mail is stored without the card slip ("Ticket de CB"), left aside on purpose: payment
  data.
- Files are protected like the present PDF: only our routes give them, to the household.
- Receipts imported before this change have their PDF only. Their text is stored when they
  are read again.

## Invalidation
- A receipt is valid or invalidated. Invalidating is done on its screen, after confirmation.
- An invalidated receipt stays visible, marked as such, but no longer counts anywhere:
  pantry, rhythms, prices, spending, labels to sort.
- The next collection, manual or automatic, reads it again from its stored PDF: this works
  even when the mail was deleted or is older than `SCAN_MAX_DAYS`. Importing its `.eml` does
  the same.
- Success: the receipt and its lines are replaced, all or nothing, and it is valid again,
  even when the new reading gives another key. If that key belongs to another receipt, the
  reading fails with this reason.
- Failure: it stays invalidated, with the reason. It is read again when the version of the
  reader grows, or when it is invalidated once more.
- A collection counts the receipts read again separately.
- Links between labels and items are not touched.

## Screens
**Tickets** (`/administration/tickets`), opened by a link in Administration
- Title: number of receipts, total spent, date of the first one.
- The visual, "the rail": each receipt is a strip of paper hanging from a rail, by date,
  grouped by month. Its length is its total; its slices are its departments, in printed
  order. The rail scrolls sideways inside its frame and opens on the newest receipt.
  An invalidated receipt is hatched and crossed out.
- Choosing a department highlights its slices on every strip and gives its total.
- Under the rail, the same receipts as a list, newest first: date, total, number of lines,
  state.
- Mails that could not be read: date, reason as received, mail identifier, stored files.

**Ticket** (`/administration/tickets/:number`), opened from a strip or from the list
- Drawn as a paper receipt: store, date and time, lines under their department in printed
  order (label, amount, quantity and unit price, or weight and price per kilo), total,
  number of pieces.
- "Capture": number, state, and for each mail its identifier, date of reading and version of
  the reader.
- "Contrôle": the extracted text, shown as is in a fixed-width font, to compare with the
  receipt; the PDF and the mail to download.
- Button "Invalider ce ticket". Once done, it says that the next collection will read it.

## Routes
- `GET /receipts`: every receipt, with its state and its amount per department.
- `GET /receipts/{number}`: every stored field, the lines, the mails, the text.
- `GET /receipts/{number}/pdf`, `GET /imports/{id}/pdf|text|mail`: the files, as attachments.
- `POST /receipts/{number}/invalidate`: 204, also when it is already invalidated.

## Acceptance criteria
1. Importing the same key twice, from two different mails, leaves one unchanged receipt.
2. A mail read stores its PDF, text and mail; the PDF is byte for byte the one received.
3. A mail that the parser refuses stores them too, and they can be downloaded.
4. The stored mail does not hold the card slip.
5. An invalidated receipt no longer counts in the pantry, the habits or the labels to sort.
6. The next collection replaces it, without its mail in the mailbox, and it counts again.
7. A failed new reading loses nothing: old lines kept, still invalidated, reason shown, and
   the following collection does not try again with the same reader.
8. A new reading that gives another key leaves one receipt, not two.
9. `GET /receipts` is newest first; amounts per department add up to the total.
10. An unknown number or a missing file answers 404; every new route refuses anyone outside
    the household (401, 403).
11. A receipt without mail trace, text or PDF still opens; the missing parts are told.
12. Without any receipt, the screen says so and leads to the collection.
13. The visual works with a keyboard and a screen reader; no page side scroll at 390 px.
14. The end of a collection refreshes both screens.

## Rules and decisions to update
- AGENTS.md, "a receipt is never changed after its import": becomes "a receipt is never
  edited; it is only replaced whole, by a new reading, after someone invalidated it".
- ADR 0006: the rail is a second bold element, allowed in Administration only. Existing
  colours, our own SVG or CSS, no chart library.
- New ADR 0012: keep the sources of each reading, and read again by invalidation.
- New migration: state of a receipt, files of `mail_import`, count of `scan_run`.

## Out of scope
Editing a receipt by hand, deleting one, invalidating several at once, search, export,
statistics (they belong to Habitudes).
