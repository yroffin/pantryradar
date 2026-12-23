# Spec: Receipts

## Import
- Source: mails from `ticket-caisse@eticket.cooperative-u.fr`, found by a collection from the mailbox
  or given as `.eml` files (`placard import mail.eml...`).
- `SCAN_MAX_DAYS` limits the collection to the mails received in the last N days. Older mails are
  neither read nor recorded: they are collected once the limit is raised or removed.
- The mailbox is `IMAP_MAILBOX`, else the folder the server marks as "all mail", else INBOX.
  It is opened read-only.
- A mail is refused when its sender is not authenticated by Gmail (ADR 0004).
- The receipt is the attachment named `Ticket de caisse*`. Others are ignored.
- The import of a receipt is all or nothing, and happens once per receipt number.
- A receipt already there is not changed by another import, unless it was invalidated.
- An unreadable mail does not stop the collection. It is recorded in `mail_import` with the reason,
  and read again only when the version of the reader grows.

## Sources
- Each mail read, successfully or not, keeps in `mail_import` its PDF, the text the parser
  received and the mail itself. A failed reading keeps what it reached.
- The stored mail has its headers, its texts and the receipt. Any other attachment, the card slip
  first, keeps its headers but not its content.
- A receipt keeps its own PDF, the text and the version of the reader it comes from, and the date
  of that reading. They may be missing on the oldest receipts.
- The files are given by our routes only, to the household, always as attachments.

## Invalidation
- `POST /receipts/{number}/invalidate` sets a receipt aside. It stays in the archive but counts
  nowhere: pantry, rhythms, prices, spending, labels to sort.
- The next collection reads it again from its stored PDF, before the new mails. The mail is not
  needed. A new mail with the same receipt, or the import of its `.eml`, does the same.
- Success: the receipt and its lines are replaced, all or nothing, and it counts again. When its
  number changes, its mails follow it.
- Failure (unreadable, no PDF stored, number of another receipt): nothing is lost, it stays
  invalidated with the reason. It is read again by a newer reader, or once invalidated again.

## Archive
- `GET /receipts`: every receipt, newest first, with its amount per department in printed order.
- `GET /receipts/{number}`: every stored field, its lines, its text and its mails.
- `GET /receipts/{number}/pdf`, `GET /imports/{id}/pdf`, `/text` and `/mail`: the files.

## Collection
- Starts on `SCAN_CRON` (every hour by default, `off` for never) and on demand (`POST /scan`,
  which answers 202 with its id at once). It runs in the server, whatever becomes of the request.
- One at a time: another start is refused (409), a scheduled one is skipped. 30 minutes at most.
- Steps: open the mailbox, search, read, save, update the list. Each has a state and a duration.
  Mails are read and saved one by one: these two steps go together.
- Counts: found and new mails, read and unreadable, imported and already known receipts, items
  removed from the list, invalidated receipts read again and those that still cannot be.
- Result: `done`; `incomplete` when it reached the end with unreadable mails or receipts; `failed` when a step
  failed. The next steps are then skipped, except the update of the list when receipts were
  imported or read again.
- A stop of the server fails the collection. What it imported is kept, and the next one goes on
  from there.
- The last 100 collections are kept in `scan_run`. `GET /scans` gives the last 20, newest first,
  `GET /scans/{id}` one of them.

## Reading
- Number: `<store>-<date>-<till>-<ticket>`. Date: local time of the shop (Europe/Paris).
- Each line: department, label as printed, amount, quantity (1 by default), weight.
- Refused: an unknown line, a sum different from the total, a wrong number of lines or
  pieces, a receipt that is not a sale.

## Labels
- A label is linked to one item, or ignored (a carrier bag). Several labels may share an item.
- Unsorted labels are listed with their department and number of purchases, the most bought
  first.
- Sorting a label takes the name of an item, whatever the case, and creates it when needed.
