# ADR 0015: Jars grouped by department on screen

Status: accepted (2026-12-24). Amends ADR 0014. Amended by ADR 0021.

## Context
Placard showed every jar in one run, by run-out day: a jar was never in the same place. ADR 0014
rejected the department as a third level above families, because it does not make sorting quicker. The
need here is another one: to find a jar.

## Decision
- Placard groups the jars under the departments printed on the receipts, as Habitudes names them.
- The department of a jar is computed from all its purchases that count: the most frequent, the
  latest when equal. It is never stored, and no level is added to the data.
- It only places the jar: stock, rhythm, review and list ignore it.

## Consequences
- Nobody has anything to fill in, and receipts already collected are enough.
- A jar may change department when the habits do, or when the shop renames one.
- The names are those of the shop, without accents. A jar named after its department (ADR 0014) shows
  under a heading of the same name.
- Rejected alternatives: sections typed by the household (to fill in jar by jar); the department of
  the latest purchase (one odd purchase would move the jar); the last 90 days only (a jar bought
  rarely would lose its place).
