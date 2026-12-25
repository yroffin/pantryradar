# ADR 0029: Tickets follows the map

Status: accepted (2026-12-26). Amends ADR 0023.

## Context
ADR 0023 left Tickets on the departments printed. Since then, Carrefour and Le Fourgon are read, and print none:
choosing "Boissons sans alcool" lit up Super U only, and gave a total that missed the other shops.

## Decision
- The rail, the choice of an aisle and its total use the places of Habitudes: the aisle of the family, else its usual
  department, else the department printed.
- One piece of code tells the place of a line, for Habitudes and for Tickets. Nothing is stored.
- The page of a receipt and the analysis of an upload keep the departments printed: they are compared with the PDF.

## Consequences
- For the same receipts, Habitudes and Tickets give the same amount for one name.
- Drawing the map again, or sorting a label, changes the slices of past receipts.
- What is not sorted yet, at a shop that prints no department, stays without aisle and does not light up.
- `GET /receipts` also reads the labels, products, families and aisles.
- Rejected: guessing the department from the name of a product (sorting does it, and a person checks it); naming the choice
  "department printed" (exact, but of no use for two shops out of three).
