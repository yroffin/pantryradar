# Change 0007: Precise products, grouped in families, with suggested names

## Goal
Follow prices per precise product (brand and quantity) while the pantry keeps reasoning on
what the household needs. On **Ranger**, both names are already filled in: one tap sorts the
label. A name that turned out wrong can be thrown away and done again.

Sorting several labels at once is change 0008, which builds on this one.

Specs concerned: `receipts.md` (Labels), `pantry.md`, `insights.md`, `shopping-list.md`,
`ui.md`.

## Two levels
- **Product**: what is bought, with its brand and quantity: "œufs plein air x12". It carries
  the labels and the prices.
- **Family**: what runs out: "œufs". It is today's `item`, and keeps the jar, the rhythm, the
  signals, the kind, the duration and the place on the list.
- A label is linked to one product, or ignored. A product belongs to one family. A family may
  have no product yet (added by hand on the list).
- Product names are unique, and so are family names, whatever the case and accents. A product
  and a family may have the same name.

## Stock of a family
Sizes must add up: 6 eggs last half as long as 12.
- The content of a product is read in its name, never stored: `x12` is 12 pieces, `250g` 250
  grams, `2x25cl` 500 millilitres. A product sold by weight uses the weight of each line.
- A family counts in the first of these units that **all** its purchases have: weight, volume,
  pieces. When there is none, one pack counts for one, as today.
- The **usual product** is the most bought one, the latest bought when equal. One unit, in
  `pantry.md`, becomes one pack of it: with "œufs x12" as usual, "œufs x6" counts for 0.5.
  For a product sold by weight, one unit is the median weight of its lines.
- "Acheté ailleurs" counts for one unit, and the duration given by a person is that of one
  unit. The rules of rhythm, trend and status are otherwise unchanged.

## Names in lower case
Every name of product or family is stored and shown in lower case, wherever it is typed.
Accents are kept.

## From a label to a product name
The stored label never changes. The name is made of its words, in printed order, then its
quantity.
- Words are separated by spaces, dots and slashes.
- **Quantity**: always last, in one form, without inner space: `250G` 250g, `1,5L` 1,5l,
  `X12` x12, `2X25CL` 2x25cl, `BK6X20CL` 6x20cl, `250 ML` 250ml. A count and a weight are both
  kept: `X6 300G` x6 300g.
- **Brand**: always kept, as is the shop's own `U`. A word the vocabulary does not know stays
  as printed: no list of brands is needed.
- Rates are kept (`30%`): they tell two creams apart.
- Left out: the final `(T)`, packaging (`PLAQ`, `SACH`, `BQ`), technical words (`UHT`, `MG`).
- The vocabulary, in French, is a fixed list in the code: abbreviations (`DX` doux, `CR`
  crème, `ENT` entière, `PL.AIR` plein air), lost accents (`OEUFS` œufs), words left out, and
  first words too vague to name a family (sauce, pain, mini). An abbreviation may depend on
  the department.
- Never guess: a word followed by a dot that the vocabulary does not know, or that has several
  meanings here, is kept as printed and reported as **to check**.
- 60 characters at most: words are dropped from the end, never the quantity.

| Label (invented) | Product | Family | To check |
|---|---|---|---|
| `BEURRE DX PLAQ.250G` | beurre doux 250g | beurre | |
| `CR.UHT ENT.30% 2X25CL` | crème entière 30% 2x25cl | crème | |
| `OEUFS PL.AIR X12 (T)` | œufs plein air x12 | œufs | |
| `SAUCE POIVRE 120G MARQUE` | sauce poivre marque 120g | sauce poivre | |
| `GRATIN DAUPH.400G` | gratin dauph 400g | gratin | dauph |

## Suggested product
1. The product of a sorted label that gives the same name, whatever it is called. It covers the
   same label with and without `(T)`.
2. Else the name built from the label; if a product has it, that product.

## Suggested family
1. The family of the suggested product, when it exists.
2. The family of a product with the same words apart from the quantity.
3. The family whose words are all in the product name, the one with the most words first.
4. Else the first word of the product name, or the first two when the first is too vague. Linking
   words and numbers do not count: "pain au lait", "sauce 3 poivres".

Ignored labels are never used. A label without any word gives two empty fields.

## Ranger
- Two fields, both filled: the product and the family. "Ranger" sorts, and the next label
  follows at once. No field takes the focus by itself: the keyboard stays closed.
- "Déjà suivis" lists the products of the suggested family, then those with the same first
  word: `OEUFS X12` shows "œufs x6". Six at most, and the number of others. Tapping one fills
  both fields without sorting: a slip would mix two sizes.
- While the person types a product, the list follows its first word. A name that is an existing
  product brings its family, which cannot be changed there.
- The screen tells the words to check, and whether the label joins a product or creates one.
- A refresh never replaces what the person typed. The next label starts afresh.
- The text of the screen no longer says that several brands may share a name.

## Redo a name
- On **Produit**, each product of the family has "Refaire": all its labels go back to Ranger.
  With several labels, each can also go back alone.
- At the bottom of **Ranger**, also when all is sorted, the ignored labels are listed with the
  same action.
- Without confirmation: no receipt changes, and sorting again restores everything. The
  screen then opens Ranger on that label.
- Until sorted again, its purchases count in no family, no rhythm and no product price.
  Spending does not change.
- A product without any label is deleted. So is a family left without product, unless a person
  put something in it: a place on the list, a signal, a kind other than the default, a duration.
- What the list lost when the label was sorted does not come back.

## Produit and prices
- The page is that of a family: stock, rhythm and purchases as today, then its products, the
  most bought first, each with its labels.
- The price is that of one product, with all its labels: the usual one first, another by
  choice. Prices of two products are never mixed.

## Liste
- An entry stays a family, one at most. It shows the usual product under its name, also in the
  copied text: "œufs (œufs plein air x12)".
- Adding by the name of a product adds its family, and the entry shows that product. When a
  family has the same name, it is the family.
- Any product of the family removes the entry once bought.

## Existing data
A new migration, all or nothing:
- items become families and keep signals, kind, duration and place on the list;
- each sorted label gets a product in its family, named by the rules above. Labels giving the
  same name share it; when they were in different families, that of the most bought label wins;
- ignored labels stay ignored;
- names go to lower case. A family name already taken is left as it is: nothing is merged.

## Routes
- `GET /labels`: each label also has `product`, `family`, `toCheck` and `similar` (products
  with their family, best first). Computed on each request, never stored.
- `POST /labels`: `{label, product, family}`, or `{label, ignore: true}`.
- `GET /labels/ignored`: the ignored labels.
- `GET /products`: every product with its family, for the list while typing.
- `POST /labels/forget`: `{labels: [...]}` sends them back to Ranger, all or nothing. 204, also
  when one is not sorted; 404 when one was never printed.
- `GET /items/{id}/insight`: the products, with their labels and prices.

## Acceptance criteria
1. Each row of the table gives these names and these words to check, with an empty database.
2. Each form of quantity above gives the form next to it, and the content it stands for.
3. `BEURRE DX PLAQ.250G` sorted as "beurre de table 250g" in "beurre": the same label with
   `(T)` suggests that product; `BEURRE DX PLAQ.500G` suggests "beurre doux 500g" in "beurre".
4. With "œufs x6" in "œufs", `OEUFS X12` suggests "œufs x12" in "œufs" and shows "œufs x6".
5. Two brands of the same product give two products.
6. Buying x12, x6 twelve days later, then x12 six days later gives 12 days per x12.
7. A family mixing a product in grams and one in pieces counts in packs.
8. A family with one product and one size has the same forecast as before this change.
9. "  Œufs " typed anywhere finds "œufs" instead of creating another family.
10. An abbreviation with two meanings follows the department; otherwise it is to check.
11. A filled label is sorted by one tap; a product already followed only fills the fields.
12. "Refaire" sends every label of the product back, deletes the product, and leaves receipts
    and spending unchanged. Sorting again as before gives the same rhythm and prices.
13. A family emptied that way is deleted; one with a signal or on the list stays.
14. An ignored label can be sent back and sorted.
15. A product price joins its labels by date, and leaves out the other products.
16. The list shows the usual product, or the one added by name.
17. The migration keeps every link, signal and entry. Names that collide do not make it fail.
18. A long name keeps its quantity and holds in 60 characters.
19. Text typed by the person survives a refresh; the next label shows its own names.
20. Everything works with a keyboard and a screen reader; no side scroll at 390 px.

## Rules and decisions to update
- New ADR 0013: products and families, contents read in names, names built from rules and a
  vocabulary in the code, without AI (ADR 0001). The rules live in `domain/`, standard library
  only.
- `pantry.md` and the comment of `Item`: a family. `AGENTS.md`: the `product` collection.
- `docs/changes/README.md`: remove the first idea, delivered by this change.
- `make demo` gets families with several sizes. Tests use invented labels, never real ones.

## Out of scope
Changing how a receipt is read, comparing products by price per kilo, litre or piece, merging
families, moving a product to another family without redoing it, editing the vocabulary on
screen, several products of one family on the list.
