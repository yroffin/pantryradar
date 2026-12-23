# Spec: Access and configuration

## Access
- Every route under `/api/placard` needs a signed-in user whose email is in `ALLOWED_EMAILS`:
  401 without a session, 403 for someone else.
- No collection can be reached through PocketBase's record API, except by a superuser.
- A session lasts 30 days, renewed when the app opens.
- `/_/` is PocketBase's admin UI, with its own superuser account.

## Variables
| Variable | Default | Meaning |
|---|---|---|
| `ALLOWED_EMAILS` | required | Emails of the household, separated by commas |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | required | OAuth client of type "Web application" |
| `IMAP_USER`, `IMAP_PASSWORD` | none | Mailbox and app password. Both or none: without them the scan is off |
| `IMAP_ADDRESS` | `imap.gmail.com:993` | IMAP server, over TLS |
| `IMAP_MAILBOX` | found by itself | Folder to read |
| `SCAN_CRON` | `7 * * * *` | When to scan (UTC) |
| `DEMO` | off | `1`: password sign-in with invented data. Refused together with Google |

- `serve` stops with a message naming the variable that is missing or wrong. `CHANGE_ME`
  counts as missing.

## Static files
- Every other path gives the web app. Files under `assets/` are cached for good, the others
  are checked each time.
