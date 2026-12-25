# ADR 0013: Precise products grouped in families, named by rules

Status: accepted (2026-12-24). Completes ADR 0001. Completed by ADR 0026.

## Context
Prices only make sense for one brand and one size. Stock only makes sense for what the household
needs, whatever the brand and size. One level of names could not serve both. Typing a precise name
for each label was also too slow.

## Decision
- Two levels: a label goes to a product ("œufs plein air x12"), a product to a family ("œufs"). The
  family is the existing `item`, with its signals and its place on the list.
- The content of a product is read in its name, not stored: a corrected name corrects the stock.
- Sizes add up in packs of the usual product, so the rules of rhythm stay the same.
- Names come from rules and a French vocabulary in `domain/`, standard library only: no AI (ADR 0001),
  and the same label always gives the same name. What is not known is kept as printed, and told.
- The migration that creates `product` names the labels already sorted with these same rules.

## Consequences
- The vocabulary covers what this shop prints and grows with it, by a change of code.
- A product named without its quantity counts as one pack.
- A family mixing products with and without a quantity counts in packages.
- Learning a word changes the names suggested, never those already given.
- Rejected alternatives: one precise level (a jar and a rhythm per size); storing the content (two
  truths, the name and the field); a list of brands (endless, and an unknown word is kept anyway).
