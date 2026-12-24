# Spec: Shopping list

- One entry per item at most. Adding twice changes nothing, except the product asked for when another
  is given: the entry keeps its date and its check mark.
- An item may be added with one of its products. An unknown product, or one of another item, is
  refused.
- Adding by name finds the item whatever the case and accents, or creates it, and says there is none
  left. The name of a product adds its item, and the entry remembers the product.
- An entry shows that product, else the usual one. So does the copied text: "œufs (œufs x12)".
- Any product of the item fulfils the entry.
- An entry can be checked while ordering, unchecked, or removed. Checked entries go last.
- A receipt removes the entries of the items it holds, when the purchase is later than the
  entry. Importing old receipts leaves the list alone.
- Sorting a label later has the same effect.
