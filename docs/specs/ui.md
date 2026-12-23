# Spec: Screens

Three tabs: Placard, Liste, Habitudes. French, phone first, 390 px wide without side scroll.

- **Placard** (`/`): a sentence naming what runs out; buttons to the review and to the labels
  to sort when there are some; the jars, three to a shelf, what runs out first; the items
  without rhythm; those that left the habits; the scan and the number of unreadable mails.
- **Avant de commander** (`/revue`): one card at a time. Right or "J'en prends", left or
  "J'en ai encore". A card leaves once its answer is saved.
- **Liste** (`/liste`): add by name, check, remove, copy as text.
- **Habitudes** (`/habitudes`): overview, then every item.
- **Produit** (`/habitudes/:id`): rhythm, trend, purchases of 12 months, price, signals, kind,
  name, duration, labels.
- **Ranger** (`/ranger`): one label at a time, with the names already used.
- A failed request is told, with a way to try again. A failed write leaves the screen as it was.
