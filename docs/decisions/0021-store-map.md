# ADR 0021: A map of the shop, with aisles of the household

Status: accepted (2026-12-25). Amends ADR 0006, ADR 0014 and ADR 0015. Amended by ADR 0023 (spending)
and ADR 0028 (reference layout).

## Context
ADR 0014 announced a visual screen to move products between jars. The departments of the receipts do
not make a map: most hold a single family, many families have none, and a family moved by hand would
go back to its department, which is computed.

## Decision
- Aisles belong to the household and are stored: a name, a column and a rank. A family has at most one
  aisle, given by a person. A product has none: it stands where its family stands.
- What nobody placed still follows the receipts: it stands in the aisle named like its department, else
  in the reserve. So nothing has to be filled in, and Placard groups the jars the same way.
- Aisles only place things. Stock, rhythm, review, list and spending ignore them.
- React Flow 13 (MIT), pinned, draws the map. One module imports it, `web/src/ui/StoreMap.tsx`, loaded with
  a dynamic import. Places, and what a drop means, are pure functions of `web/src/screens/plan.ts`, tested
  without a browser.
- The map lays the aisles out as seen from above, but draws the products from the front, as boxes
  on shelves, where their names have room. A jar is a family, whose products share one stock: drawing a product as
  a jar would show a stock it does not have. One box for all, in the colour of the family: guessing a shape from
  a name would often be wrong.
- Rearranging takes a screen of 1024 px. Under that, the map is read only: the exception to "phone first".
- Every drag has its equivalent in the panel, as every swipe has its button (ADR 0006).

## Consequences
- An aisle keeps its place by hand. Crates and families are placed by the app, so they may shift.
- The rank of the aisles is written again each time one moves.
- Undoing is a second move, made by the web app: nothing is kept on the server.
- Rejected alternatives: a treemap (everything moves with each receipt); shelves in columns (not a map);
  our own SVG (zoom, dragging and scrolling at the edges to maintain); dnd-kit (no zoom); a canvas (no
  Tailwind, text to draw by hand); aisles linked to departments by a table (endless, ADR 0014).
