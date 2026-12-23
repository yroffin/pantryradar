# Change 0002: Read discounts and returns

## Goal
The parser was written from a single real receipt. Discounts, vouchers and returns are
probably printed differently: today those receipts fail, on purpose.

## To do first (me)
- Run the first scan, look at the failures in `mail_import`, and copy here the unknown lines,
  without personal data.

## Specs
- receipts.md, Reading: how each kind of line is read.

## Acceptance criteria
- A discount lowers the amount of the line above it, and the total still matches.
- A return never counts as a purchase.
- `ReceiptReader.Version` grows, and the failed mails are imported at the next scan.
- One invented receipt per case in testdata/.

## Out of scope
- Statistics on discounts.
