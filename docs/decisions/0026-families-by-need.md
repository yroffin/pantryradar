# ADR 0026: Families by need, from a file

Status: accepted (2026-12-25). Replaces ADR 0014. Completes ADR 0013.

## Context
ADR 0014 suggested the department printed on the receipt as a provisional family. Nobody refined them: on real
receipts, nine lines out of ten were in a family that is a department. Its rhythm mixed dozens of products, and
said nothing of what to buy again. Some shops print no department at all.

## Decision
- A new product goes to the family of its need: what replaces what at home, whatever the brand, the size and
  the shop. The department is never suggested any more.
- A vocabulary gives the needs, by the beginning of the product name. It is a text file: a base embedded in
  the binary, completed by an optional `needs.txt` of the household in the data directory.
- The family where the household put the products of a need goes before the name in the file.
- Without a known need, a product is its own family, told as to check: one jar too many rather than a false rhythm.
- A wrong file stops the startup: a line left out in silence would send products to the wrong place.

## Consequences
- The household changes the needs with a restart, without a new build. A new version still brings its base.
- Only the beginning counts, so a need named further in a label is missed rather than guessed.
- Labels already sorted stay where they are. "Réinitialiser" sorts them all again.
- More jars than with departments, many of them bought once.
- Rejected: the first word of the name (many families that are abbreviations or brands); a collection edited in
  PocketBase or on screen (more to build, and the base could no longer evolve); moving the products already
  sorted at startup (nothing is sorted without a person).
