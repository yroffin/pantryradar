# Spec: Receipts

## Import
- Source: mails found by a collection from the mailbox, or given as `.eml` files
  (`placard import mail.eml...`). Two kinds:
  - those of Super U, from `ticket-caisse@eticket.cooperative-u.fr`;
  - those the household forwards: from an address of `ALLOWED_EMAILS` to `<user>+tickets@<domain>`,
    the address of `IMAP_USER` with a tag. One receipt per mail, whatever the subject. No other mail
    of the household is opened.
- Files given in the app are another source (Upload).
- `SCAN_MAX_DAYS` limits the collection to the mails received in the last N days. Older mails are
  neither read nor recorded: they are collected once the limit is raised or removed.
- The mailbox is `IMAP_MAILBOX`, else the folder the server marks as "all mail", else INBOX.
  It is opened read-only.
- A mail is refused when its sender is not authenticated by Gmail (ADR 0004). With `ACCEPT_WITHOUT_DMARC=1`, a
  mail of Super U that Gmail gave no DMARC verdict is accepted when it holds a valid DKIM signature of the
  very domain of the shop (ADR 0025). So
  it is for one collection started with `withoutDmarc`. A DMARC verdict other than `pass` always refuses it. A mail found in the folder
  the server marks as `\Sent` needs no verdict: the owner of the mailbox sent it (ADR 0017). Nor does a
  file given to `placard import` that has none, when its sender is in `ALLOWED_EMAILS`.
- In a mail of Super U, the receipt is the attachment named `Ticket de caisse*`, and must be one of
  this shop. Others are ignored.
- In a forwarded mail, it is the PDF, attached or inline, whose text is that of a known shop. PDFs of
  an unknown format are left out when another is recognised. Two receipts, no PDF or no known format:
  the mail is unreadable, with the reason.
- The import of a receipt is all or nothing, and happens once per receipt number.
- A receipt already there is not changed by another import, unless it was invalidated.
- An unreadable mail does not stop the collection. It is recorded in `mail_import` with the reason,
  and read again only when the version of the reader grows, or when `ACCEPT_WITHOUT_DMARC=1` or
  `withoutDmarc` now accepts it.
- A refused sender is told with the verdicts of Gmail: `dmarc`, `dkim` (of the domain of the sender only) and `spf`,
  `none` when one is missing.

## Upload
- `POST /uploads/analyse`, then `POST /uploads`, both with the files themselves (`files`, 20 at most, 5 MB each), for someone
  signed in. The answer has one result per file, in their order (ADR 0027).
- The format is recognised by the text of the PDF, by one shop only: receipt of Super U, receipt of Carrefour, invoice of
  Le Fourgon. The name of the file is neither used nor stored.
- State of a file: `ready`; `known`, when its number is already there, whatever its channel, or twice in the same
  upload; `refused`, recognised but not read safely, or too big, with the reason; `unknown`, no known format. A bad file does
  not stop the others. The number of an invalidated receipt is ready: loading replaces the receipt.
- A file ready comes with what would be written: its receipt, its lines, whether it replaces one, and the labels
  that are neither sorted nor ignored.
- The analysis writes nothing, not even in the history.
- The loading reads the files again, and writes those that are ready (`loaded`), each one whole or not at all. It keeps the
  PDF and its text, as for a mail, and there is no mail. What changed since the analysis is told by the new states.
- It is a collection of origin `upload`, without mailbox: it is in the history with the shops it met, updates the list, and is
  refused (409) while a collection runs. A closed browser does not stop it.
- A receipt loaded is like any other: it can be invalidated, and is read again from its PDF.

## Sources
- Each mail read, successfully or not, keeps in `mail_import` its PDF, the text the parser
  received and the mail itself. A failed reading keeps what it reached.
- Its subject, 200 characters at most, and its date are kept too. The oldest mails have none.
- The PDF of an unknown format is kept when it is the only one of its mail.
- The stored mail has its headers, its texts and the receipt. Any other attachment, the card slip
  first, keeps its headers but not its content.
- A receipt keeps its own PDF, the text and the version of the reader it comes from, and the date
  of that reading. They may be missing on the oldest receipts.
- The files are given by our routes only, to the household, always as attachments.

## Origin
- A receipt has a retailer (`u`, `carrefour`, `fourgon`), given by its text, and a channel: `shop_mail` when the
  shop sent it, `forwarded` when the household did, `upload` when it was given as a file. The screens call both its source.
- A receipt of Carrefour has a banner (`contact`, `market`, `express`), given by its first line. Those of
  Super U and Le Fourgon have none. Labels and products are grouped by retailer, whatever the banner.
- Read again, it takes the retailer of the new reading and keeps its first channel. So does a receipt
  that came both ways.
- Each mail keeps its own channel, retailer and banner, failures included. Without retailer, the format was not
  recognised, or the mail was refused before its PDF was read.
- Origins and banners are information: stock, rhythms, prices and list do not use them.

## Invalidation
- `POST /receipts/{number}/invalidate` sets a receipt aside. It stays in the archive but counts
  nowhere: pantry, rhythms, prices, spending, labels to sort.
- The next collection reads it again from its stored PDF, before the new mails. The mail is not
  needed. A new mail with the same receipt, or the import of its `.eml`, does the same.
- Success: the receipt and its lines are replaced, all or nothing, and it counts again. When its
  number changes, its mails follow it.
- Failure (unreadable, no PDF stored, number of another receipt): nothing is lost, it stays
  invalidated with the reason. It is read again by a newer reader, or once invalidated again.

## Reading every receipt again
- `POST /receipts/reread` starts a collection that first reads every receipt again from its stored PDF, valid
  or invalidated, then the new mails. It answers like `POST /scan`: 202 with its id, 409 when one runs or
  without mailbox.
- Success: the receipt and its lines are replaced, all or nothing, and it counts, invalidated before or not.
- Failure (unreadable, no PDF stored, number of another receipt): the receipt stays as it was, valid or not,
  with the reason. A valid one still counts, and is not read again by itself.
- Receipts are replaced one by one: if the mailbox does not answer or the server stops, the others still count.
- Labels, products, families and signals do not change.

## Archive
- `GET /receipts`: every receipt, newest first, with its origin, its banner and its amount per place (`places`), in the order
  they appear on it. The place of a line is the one of the spending (insights.md): where its family stands, whatever the shop; for a label to sort or
  ignored, the aisle named like the department printed, else this department; else none (""). Computed on each request, with one name for
  those that differ by case or accents only. An invalidated receipt has its places too, but does not count in the usual department
  of a family. The page of a receipt and the analysis of an upload tell the departments printed.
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
  newest first, and each purchase its receipt, retailer and banner.
- Purchases on invalidated receipts are given and marked, but are in no count nor total.

## Collection
- Starts on `SCAN_CRON` (every hour by default, `off` for never) and on demand (`POST /scan`,
  which answers 202 with its id at once; `{"withoutDmarc": true}` accepts, this time, the mails signed without DMARC verdict). It runs in the server, whatever becomes of the request.
- One at a time: another start is refused (409), a scheduled one is skipped. 30 minutes at most.
- Steps: open the mailbox, search, read, save, update the list. Each has a state and a duration.
  Mails are read and saved one by one: these two steps go together.
- Counts: found and new mails, read and unreadable, imported and already known receipts, items
  removed from the list, receipts read again and those that could not be.
- Result: `done`; `incomplete` when it reached the end with unreadable mails or receipts; `failed` when a step
  failed. The next steps are then skipped, except the update of the list when receipts were
  imported or read again.
- A stop of the server fails the collection. What it imported is kept, and the next one goes on
  from there.
- The last 100 collections and uploads are kept in `scan_run`. `GET /scans` gives the last 20, newest first,
  `GET /scans/{id}` one of them.

## Reading
- Number: `<store>-<date>-<till>-<ticket>`. Date: local time of the shop (Europe/Paris).
- Each line: department, label as printed, amount, quantity (1 by default), weight.
- The shop is recognised by the text of the PDF, by one shop only:
  - Super U: `*** VENTE ***` and `Nombre de lignes d'article`;
  - Carrefour: a line `CONTACT <town>`, `MARKET <town>` or `EXPRESS <town>`, then `TVA Produit QTE x P.U. Montant €`.
- Refused, Super U: an unknown line, a sum different from the total, a wrong number of lines or
  pieces, a receipt that is not a sale.
- Carrefour: the number starts with `carrefour-`, and there is no department. The total is the one before
  loyalty money is taken off. A line `0.435kg x 6.40€/kg` gives its weight to the article above.
- Refused, Carrefour: an unknown line among the articles, no article, quantity × price different from the
  amount, lines or payments that do not add up to the total, two different dates, a weight
  without article, of zero, of several pieces, given twice, or whose price is more than one cent away from the
  amount. Discounts and returns are not known.
- Le Fourgon, given as a file only: a line `LE FOURGON | SAS`, then `Produits Qté Prix u. HT TVA (%) Total HT`. The number is the
  one printed after `lefourgon-`. The day is "Date d'émission"; there is no time, and no screen shows one. No
  store and no department.
- Its prices are printed without VAT, and what was paid counts: the amount of a line is its total plus its VAT, rounded
  to the cent line by line.
- Its labels are kept as printed, `Penne [350g] [Le Fourgon]`, on one or two lines. The line under one (`EAN : <code>` or `-`)
  is only kept in the text.
- Refused, Le Fourgon: an unknown line among the products, no product, quantity × price different from the total of the line,
  a line of zero or less, no number or no date, lines that do not give the printed total without VAT, VAT of each rate, total
  VAT and total with VAT. So is an invoice that shows a deposit: their layout is not known.

## Labels
- A label is linked to one product, or ignored (a carrier bag). Several labels may share a product.
- Unsorted labels are listed with their department, their retailers and number of purchases, the most
  bought first, and with the names suggested for them. Labels suggested the same new product are suggested
  the same family, the one of the most bought.
- A label printed by two shops is one label, linked to one product.
- Sorting a label takes the name of a product and of its family (pantry.md). Each is found whatever
  the case and accents, or created. A product already there keeps its family.
- `POST /labels/batch` sorts any number of labels at once, all or nothing. A refusal names the label and the
  reason: never printed, already sorted or ignored, name empty or too long, new product given two
  families. It never replaces an earlier choice.
- `POST /labels/forget` sends labels back to those to sort, all or nothing, ignored ones included.
  No receipt changes. A product left without label is deleted. So is its family when it has no other
  product, unless a person put something in it: a place on the list, a signal, a kind, a duration. What sorting removed from the list does not come back.
- `POST /reset` forgets all that people made of the receipts, all or nothing: the links of the labels, ignored ones included,
  the products, the families with their settings and signals, the shopping list, the aisles. Receipts, mails and collections do
  not change, so every label is to sort again.

## Names read in labels
- The name of a product is made of the words of its label, in printed order, then its quantity in one
  form: `x12`, `250g`, `1,5l`, `2x25cl`, `x6 300g`. The label itself never changes.
- Brands and rates (`30%`) are kept, but the brand that ends a label sold by Le Fourgon only, between brackets, is left out. The final `(T)`, packaging and technical words are left out, and so is
  `KG` without a number.
- A vocabulary in the code spells out abbreviations and gives accents back. Some abbreviations
  depend on the department.
- A word it does not know is kept as printed. Followed by a dot, or with several meanings, it is told
  as to check.
- Carrefour cuts its labels at 18 or 20 characters, depending on the shop: the last word of one of 18 or more
  is told as to check.
- 60 characters at most: words are dropped from the end, never the quantity.
- Suggested product: that of a sorted label giving the same name, else the name read.
- Suggested family, the first that applies:
  - that of the product, else of the same product in another quantity;
  - when its need is known (Needs), the family that holds the most products of this need, whatever its name; else
    the family named like the need, created when there is none;
  - the family whose words begin the name of the product;
  - else the name of the product without its quantity, told as a family to check (`familyToCheck`).
  The department is never suggested. It only tells which terms of the needs count: that of the latest purchase.
- The products of the suggested family, then those with the same first word, are given with it.
- Suggestions are computed on each request. Ignored labels are not used.

## Needs
- A need is what the household runs out of ("croissants"), with the terms that begin the names of its products.
- A term is compared with the name read in the label, without accents, plural nor quantity. Only sizes and
  numbers may come before it: "mini pizza" is a pizza, "salade de riz" is not "riz".
- A term may be limited to the departments whose name contains a word. The longest term wins, then the most
  precise department.
- When the shop may have cut the label, its last word also stands for a word it begins, from 4 letters, unless
  two needs could be meant.
- The base is in the app (`internal/infrastructure/needs/needs.txt`). `needs.txt`, in the data directory, completes it
  when it is there: a new name adds a need, a name of the base replaces its terms, a name without term removes it, and
  a term already in another need leaves it. Removing a need the base does not have changes nothing.
- One need per line, `name: term | term @department`; `#` starts a comment line. Both files are read at startup.
  A line that cannot be read, a name given twice, or a term given to two needs for the same department stops the app,
  with the file and the line.
- They only change the suggestions, never what is sorted. `POST /reset` leaves the file alone.
