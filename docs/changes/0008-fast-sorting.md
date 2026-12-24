# Change 0008: Sort the good suggestions in one tap

## Goal
When the suggestions are right, sorting ten labels takes one tap instead of ten. Needs change
0007.

Specs concerned: `receipts.md` (Labels), `ui.md` (Ranger).

## Ready labels
A label is **ready** when both its names are suggested and no word is to check. The others are
sorted one by one, on the screen of change 0007.

## Ranger
- With two ready labels or more, the screen opens on a batch: the ten most bought at most.
- Each row shows the product, its family, and the label as printed. It says when the product or
  the family is new.
- Every row is ticked. Unticking one leaves it out of this tap: it goes to the one by one.
- Tapping the names of a row opens its two fields in place, to correct them. "Ignorer" is there
  too.
- One button, always visible, with the count: "Ranger ces 10 produits". The next batch follows.
- When no batch is left, the remaining labels come one by one. A link leads there at any time.
- One by one, "Ranger" is under the thumb and Enter does the same.

## Undo
- After each tap, batch or single, sorted or ignored, a line tells what was done, with
  "Annuler". It stays until the next tap or until the screen is left.
- "Annuler" sends these labels back, as "Refaire" does in change 0007.

## Route
`POST /labels/batch`: `{labels: [{label, product, family}]}`, 50 at most, all or nothing.
An error names the label concerned.

## Acceptance criteria
1. Ten ready labels are sorted by one tap, without opening the keyboard.
2. A label with a word to check or without a name is never in a batch.
3. An unticked row is not sorted, and comes back one by one.
4. A corrected row is sorted with its new names.
5. Two rows of the same new family create it once; two rows of the same product share it.
6. When one row is refused, nothing is sorted, the screen says which one, and the ticks and
   corrections are kept.
7. "Annuler" after a batch sends all its labels back, and deletes the products and families it
   created.
8. With no or one ready label, the screen opens one by one.
9. A refresh of the data changes neither the ticks nor the corrections.
10. Everything works with a keyboard and a screen reader; no side scroll at 390 px.

## Out of scope
Sorting without any tap, swiping, choosing the size of the batch, undoing older taps (that is
"Refaire", on Produit).
