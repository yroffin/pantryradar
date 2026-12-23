# Spec: Shopping list

- One entry per item at most. Adding twice changes nothing.
- Adding by name finds the item whatever the case, or creates it, and says there is none left.
- An entry can be checked while ordering, unchecked, or removed. Checked entries go last.
- A receipt removes the entries of the items it holds, when the purchase is later than the
  entry. Importing old receipts leaves the list alone.
- Sorting a label later has the same effect.
