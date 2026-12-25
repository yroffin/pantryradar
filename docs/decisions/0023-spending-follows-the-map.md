# ADR 0023: Spending follows the map

Status: accepted (2026-12-25). Amends ADR 0021. Amended by ADR 0029 (Tickets).

## Context
ADR 0021 says that aisles only place things, and that spending ignores them. Habitudes then told the
departments printed on the receipts: other names than Placard, two bars for one place when two shops name it
differently, and only the five largest, without the rest.

## Decision
- In Habitudes, a family spends where its jar stands: its aisle, else its usual department. Moving it moves
  its past purchases too. Nothing is stored.
- Every line counts once. A label to sort, or ignored, has no family: it follows the department printed, and is
  told apart.
- Stock, rhythm, review and list still ignore the aisles. Tickets keeps the departments printed.

## Consequences
- Habitudes and Tickets may give different amounts for one name.
- Drawing the map again changes the spending shown for the past.
- Rejected: families without aisles (a long list), one group for all the labels to sort (it hides where the
  money went).
