# ADR 0028: A reference layout to stock the shop

Status: accepted (2026-12-25). Amends ADR 0021. Uses the needs of ADR 0026.

## Context
The map starts empty: every family waits in the reserve, in crates named after some 70 departments. Placing two hundred
families by hand is long. ADR 0021 rejected "aisles linked to departments by a table", as endless.

## Decision
- A text file embedded in the binary, `layout.txt`, gives 17 aisles with their column, their needs, and beginnings of words of
  departments. It is our own synthesis of public lists of departments and courses on the layout of shops.
- It only feeds a proposal that a person corrects and accepts. What it does not know stays in the reserve. So the table has no need
  to be complete, which answers the objection of ADR 0021.
- The need goes before the department: receipts print olives under the fish department.
- What the household did goes before the file: its aisles never move, and one that already holds two families of a kind receives the others.
- The proposal is computed on each request, never stored, so it can be used again after new purchases.
- The app reads no site of a shop. The sources were consulted once, to write the file.
- A test refuses a need of the base that has no aisle, or two.

## Consequences
- A new need in `needs.txt` also needs its aisle in `layout.txt`. Those a household adds in its own file follow their department.
- A new version may propose otherwise. It never moves what is placed.
- Undoing stays a second move made by the web app (ADR 0021): the families, then each aisle created.
- Rejected: reading the sites of shops at run time (they change, refuse robots, and it sends requests out for a layout that hardly
  changes); several layouts to choose from (the household arranges the one it gets); a list or a summary instead of the map (it
  does not show the layout, nor what is already there).
