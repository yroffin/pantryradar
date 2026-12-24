# Spec: Pantry

An item is a family of products ("beurre"), whatever their brand and size: it is what runs out. Its
stock is estimated each time, never stored. A family may be as wide as a department of the shop
("laits et derives"): its products then share one stock and one rhythm. A product ("beurre doux 250g") is what is bought: it
belongs to one family and carries the labels and the prices.

The products followed in a family are those bought at least once, on receipts that count. The usual
one comes first, then the most bought, the latest when equal. `GET /pantry` gives their IDs and names
with each family (`products`, empty when there is none).

The department of a family is the one printed on the receipts for most of its purchases, the latest
when equal, then the first by name. Every purchase that counts is used, however old. It is computed,
never stored, and only places the jar on screen. `GET /pantry` gives it as printed (`department`, empty
when never bought or bought without department).

Names of families and products are in lower case, wherever they are typed. Each is unique among its
kind, whatever the case and accents. A family and a product may share a name.

## Units
- The content of a product is read in its name: `x12` is 12 pieces, `2x25cl` 500 millilitres. A
  product sold by weight uses the weight of each line.
- A family counts in the first of weight, volume and pieces that all its purchases have. Without
  one, each package counts for one.
- The usual product is the most bought, the latest when equal. One unit is one pack of it: with
  "œufs x12" as usual, "œufs x6" counts for 0.5. When it is sold by weight, one unit is the median
  weight of its purchases.

## Rhythm
- Purchases of the same day count as one shopping day.
- The rhythm needs 3 shopping days. Under that, it is unknown, unless a person gave the
  duration of one unit (`manual_days`).
- Duration of one unit: median of the intervals between shopping days, each divided by the
  quantity bought at its start. One long holiday does not bend it.
- Trend: with 6 intervals or more, the median of the last 3 is compared with the older ones.
  It is told from a change of 25 %.

## Stock
- Run-out day: last purchase + duration × quantity. The level is the share left, from 0 to 1.
- Status:
  - `low`: under 7 days left, or someone said there is none left;
  - `ok`: 7 days or more;
  - `unknown`: no rhythm;
  - `forgotten`: not bought for more than 3 times its expected duration, and no news since.

## What people say
- "J'en ai encore": the item is not proposed for a quarter of its duration, 3 days at least,
  and cannot run out before that.
- "Il n'y en a plus": low at once, until the next purchase.
- "Acheté ailleurs": counts as a purchase of one unit, and removes the item from the list.
- What was said before the last purchase no longer counts.

## Kinds
- `cyclic` (default): proposed when low.
- `always`: proposed before every order.
- `occasional`: never proposed, unless someone said there is none left.

## Review before an order
- Proposes the items that are low, not silenced and not on the list.
- "J'en prends" adds the item to the list, with the product selected when the family has two or more:
  the usual one, unless another is chosen. The choice does not change the usual product.
- "J'en ai encore" records the signal, for the whole family.
