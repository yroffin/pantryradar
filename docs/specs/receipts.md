# Spec: Receipts

## Import
- Source: mails from `ticket-caisse@eticket.cooperative-u.fr`, found by a scan of the mailbox
  or given as `.eml` files (`placard import mail.eml...`).
- A scan runs on `SCAN_CRON` (every hour by default) and on demand (`POST /scan`). One scan at
  a time: another one is refused.
- The mailbox is `IMAP_MAILBOX`, else the folder the server marks as "all mail", else INBOX.
  It is opened read-only.
- A mail is refused when its sender is not authenticated by Gmail (ADR 0004).
- The receipt is the attachment named `Ticket de caisse*`. Others are ignored.
- The import of a receipt is all or nothing, and happens once per receipt number.
- An unreadable mail does not stop the scan. It is recorded in `mail_import` with the reason,
  and read again only when the version of the reader grows.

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
