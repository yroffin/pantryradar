# ADR 0025: Mails signed by the shop, without DMARC verdict

Status: accepted (2026-12-25). Amends ADR 0004.

## Context
ADR 0004 asks for `dmarc=pass`. Gmail gives no DMARC verdict when the domain publishes no policy. In the mailbox
of the household, the mails of Magasins U have none until August 2026, and `dmarc=pass` since September. The older ones hold a
valid DKIM signature of `eticket.cooperative-u.fr`: real receipts were refused.

## Decision
- `ACCEPT_WITHOUT_DMARC=1`, off by default, accepts a mail of a shop when Gmail gave no DMARC verdict at all and
  found a valid DKIM signature of the very domain of the shop. Anything but `0` or `1` stops the start.
- A box on the screen that starts a collection does the same for this collection only. It can only accept more: it
  does not turn the setting off. Scheduled collections follow the setting.
- Any DMARC verdict other than `pass` still refuses the mail, and so does a signature of another domain, a
  parent one included. SPF alone proves nothing about the address shown.
- It does not apply to the mails of the household: their proof is that of ADR 0017.
- Mails refused for this reason only are read again once the option is set, or the box ticked. The reader tells which.

## Consequences
- A signature of the shop needs its key: a forged mail is still refused. What is lost is the policy of the shop,
  which did not exist at the time.
- Anyone of the household can tick the box. They can already change everything else (ADR 0017).
- Turning the option off keeps the receipts already imported.
- Rejected: accepting them always (the check of ADR 0004 is lifted only on demand); a limit on the date of
  the mail (it is written by the sender).
