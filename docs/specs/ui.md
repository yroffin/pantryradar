# Spec: Screens

Four tabs: Placard, Liste, Habitudes, Administration. French, phone first, 390 px wide without side scroll.

- **Placard** (`/`): a sentence naming what runs out; buttons to the review and to the labels
  to sort when there are some; the jars, three to a shelf, what runs out first; the items
  without rhythm; those that left the habits; the number of unreadable mails, as a link to
  Administration.
- **Avant de commander** (`/revue`): one card at a time. Right or "J'en prends", left or
  "J'en ai encore". A card leaves once its answer is saved.
- **Liste** (`/liste`): add by name, check, remove, copy as text.
- **Habitudes** (`/habitudes`): overview, then every item.
- **Produit** (`/habitudes/:id`): rhythm, trend, purchases of 12 months, price, signals, kind,
  name, duration, labels.
- **Ranger** (`/ranger`): one label at a time, with the names already used.
- **Administration** (`/administration`): the button that collects the receipts, the outcome of the
  last collection or that one is running, the number of unreadable mails, the last 20 collections.
  It tells the age limit when there is one, and the variables to set when there is no mailbox.
- **Collecte** (`/administration/collectes/:id`): date, result, origin, duration, and the five steps
  on a line, with their state, counts and duration. The reason of a failure is shown as received.
- While a collection runs, both refresh every second. When it ends, every screen is refreshed.
- A failed request is told, with a way to try again. A failed write leaves the screen as it was.
