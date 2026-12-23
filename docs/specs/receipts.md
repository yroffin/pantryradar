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
- An unreadable mail does not stop the collection. It is recorded in `mail_import` with the reason,
  and read again only when the version of the reader grows.

## Collection
- Starts on `SCAN_CRON` (every hour by default, `off` for never) and on demand (`POST /scan`,
  which answers 202 with its id at once). It runs in the server, whatever becomes of the request.
- One at a time: another start is refused (409), a scheduled one is skipped. 30 minutes at most.
- Steps: open the mailbox, search, read, save, update the list. Each has a state and a duration.
  Mails are read and saved one by one: these two steps go together.
- Counts: found and new mails, read and unreadable, imported and already known receipts, items
  removed from the list.
- Result: `done`; `incomplete` when it reached the end with unreadable mails; `failed` when a step
  failed. The next steps are then skipped, except the update of the list when receipts were
  imported.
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
