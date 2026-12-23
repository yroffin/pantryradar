# Spec: Pantry

An item is a generic product of the household ("Beurre"), whatever its brand. Its stock is
estimated each time, never stored.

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
- "J'en prends" adds to the list, "J'en ai encore" records the signal.
