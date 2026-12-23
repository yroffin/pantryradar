# ADR 0010: Collect the receipts in the background, with a history

Status: accepted (2026-12-24)

## Context
The first collection may read years of mail. It ran inside the HTTP request that asked for it,
and left no trace but the unreadable mails: nobody could tell whether the hourly one worked.

## Decision
- A collection is a goroutine of the server. The button and the cron job start the same one, a
  lock in memory allows one at a time.
- Its progress is saved in the collection `scan_run` after each mail; the last 100 are kept.
- The web app asks for it every second while it runs. PocketBase's realtime would need open
  rules on the collection (ADR 0001).
- The port `Mailbox` opens a session (search, read), so that each step can be told apart.
- A stop of the server interrupts the collection before the database closes. At start, one still
  marked as running is closed as failed.
- A bug (panic) on a mail fails the collection, not the server.

## Consequences
- A collection does not resume by itself, but nothing is lost: mails already read are skipped.
- The lock holds for one process: a dedicated instance (ADR 0001).
- Reasons of failures are shown to the household. The adapter keeps the password out of them.
