# Spec: Pantry

An item is a family of products ("beurre"), whatever their brand and size: it is what runs out. Its
stock is estimated each time, never stored. It is meant to be one need, what replaces what at home: the products of
a family share one stock and one rhythm, however wide a person makes it. A product ("beurre doux 250g") is what is bought: it
belongs to one family and carries the labels and the prices.

The products followed in a family are those bought at least once, on receipts that count. The usual
one comes first, then the most bought, the latest when equal. `GET /pantry` gives their IDs and names
with each family (`products`, empty when there is none).

The department of a family is the one printed on the receipts for most of its purchases, the latest
when equal, then the first by name. Every purchase that counts is used, however old. It is computed,
never stored, and only places the jar on screen, and its spending, where nobody gave it an aisle. `GET /pantry` gives it as printed (`department`, empty
when never bought or bought without department).

Names of families and products are in lower case, wherever they are typed. Each is unique among its
kind, whatever the case and accents. A family and a product may share a name.

## Aisles
An aisle is a part of the shop, as the household draws it on the map (ui.md): a name, a column and a rank
in it, from 0 without gap. It only places things, and the spending of Habitudes
(insights.md): stock, rhythm, review and list ignore it.

- A family stands in the aisle where someone placed it, else in the aisle named like its department,
  whatever the case and accents, else in the reserve. A product stands where its family stands.
  `GET /pantry` gives the aisle (`aisleId`, `aisle`) and whether someone placed it there (`placed`).
- `GET /aisles`, `POST /aisles`, `PATCH /aisles/{id}` (name and place), `DELETE /aisles/{id}`. The aisles of
  a column make room for one that comes. One where someone placed a family is not deleted (400). The
  families there by their department only go back to the reserve.
- `POST /items/place` puts families in an aisle, in a new one, or back in the reserve, all or nothing.
- `POST /products/{id}/move` puts a product in a family, or in a new one, all or nothing. Its labels,
  purchases and prices follow. Signals and the place on the list stay with the former family; the entry
  then asks for its usual product, and for the one moved again if it comes back.
- The former family is deleted when it has no other product, unless a person put something in it, as when
  labels are sorted again (receipts.md). Its aisle does not count.
- A family on the list that receives a product bought since leaves the list, as after a sorting.
- A name already given to another aisle, or family, is refused (409), with that name (`taken`), also when renaming
  (`PATCH /items/{id}`).
- `PATCH /products/{id}` renames a product. Its labels, purchases, prices, family and place on the list stay. Its quantity is
  read again in the new name (Units), which may change the stock and the rhythm of its family. The name of
  another product is refused the same way: two products are never merged.

### Stocking the shop
A reference layout, how a French supermarket is usually laid out, proposes an aisle for the families of the reserve
(ADR 0028). It is `layout.txt`, embedded in the app: aisles with their column, the needs (receipts.md) that stand there, and beginnings
of words of departments. A wrong line stops the startup.

- `GET /aisles/proposal` writes nothing. It gives the aisles that would receive something, without ID when they would be created, their
  families, and the families that nothing places (`unknown`). Families standing in an aisle, placed or by their department, are
  never in it.
- The reference aisle of a family is that of its need: the need of the same name, else the one most of its products have, the
  first by name when equal. Without any, it is that of its department, by the longest beginning of a word found. Else it is unknown.
- The aisle proposed is the one of the household with the same name, whatever the case and accents; else the one where someone placed
  the most families of this reference aisle, two at least; else a new one.
- When the department tells another aisle than the need, the family gives it (`otherAisle`).
- New aisles stand right of the others, in the columns of the layout, without empty one. The others do not move.
- `POST /aisles/stock` takes aisles, new or not, with their families, all or nothing, and gives the IDs of those created. A family that
  left the reserve is refused (409) with its name (`moved`), a name of aisle already used too (`taken`).
- A family left out stays in the reserve, unless an aisle created has the name of its department.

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
