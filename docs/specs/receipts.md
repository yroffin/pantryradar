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

## Search
- `GET /receipts/search?q=`: the purchases whose label or product has the words typed, computed on
  each request.
- Each word must start a word of the label as printed, of the name read in it, or of the name of its
  product, in any order, whatever the case and accents. A plural in `s` or `x` finds the singular. Under two
  letters or digits: 400. The names of families and departments are not searched: a family as wide as
  a department would bring everything it holds.
- Results are grouped by place: the families, the most bought first, then the labels to sort, then the
  ignored ones. Each gives its labels, the most bought first, with their product and their purchases,
  newest first, and each purchase its receipt.
- Purchases on invalidated receipts are given and marked, but are in no count nor total.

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
- A label is linked to one product, or ignored (a carrier bag). Several labels may share a product.
- Unsorted labels are listed with their department and number of purchases, the most bought
  first, and with the names suggested for them.
- Sorting a label takes the name of a product and of its family (pantry.md). Each is found whatever
  the case and accents, or created. A product already there keeps its family.
- `POST /labels/batch` sorts 50 labels at most, all or nothing. A refusal names the label and the
  reason: never printed, already sorted or ignored, name empty or too long, new product given two
  families. It never replaces an earlier choice.
- `POST /labels/forget` sends labels back to those to sort, all or nothing, ignored ones included.
  No receipt changes. A product left without label is deleted. So is its family when it has no other
  product, unless a person put something in it: a place on the list, a signal, a kind, a duration. What sorting removed from the list does not come back.

## Names read in labels
- The name of a product is made of the words of its label, in printed order, then its quantity in one
  form: `x12`, `250g`, `1,5l`, `2x25cl`, `x6 300g`. The label itself never changes.
- Brands and rates (`30%`) are kept. The final `(T)`, packaging and technical words are left out.
- A vocabulary in the code spells out abbreviations and gives accents back. Some abbreviations
  depend on the department.
- A word it does not know is kept as printed. Followed by a dot, or with several meanings, it is told
  as to check.
- 60 characters at most: words are dropped from the end, never the quantity.
- Suggested product: that of a sorted label giving the same name, else the name read.
- Suggested family: that of the product; else of the same product in another quantity; else the
  family whose words are all in the name; else the department of the latest purchase, as printed but
  in lower case, or the family already of this name whatever its accents. Without department, or when
  it is too long for a name: the first word of the name, or two when the first is too vague (sauce,
  pain). Linking words and numbers do not count.
- The products of the suggested family, then those with the same first word, are given with it.
- Suggestions are computed on each request. Ignored labels are not used.
