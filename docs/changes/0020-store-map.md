# Change 0020: Store map

Status: implemented.

Goal: see the products as in a shop seen from above, by aisle and family, and rearrange them by drag
and drop on a computer. A phone shows the same map, to find a product.
Specs concerned: pantry.md, ui.md. Decisions: ADR 0021 to write.

## Decisions
All three are accepted, and go into ADR 0021.
1. **Aisles are stored.** ADR 0015 computes the department and never stores it, and ADR 0014 rejects a
   level above families. A family moved by hand has to stay where it was put. ADR 0021 amends both:
   an aisle belongs to the household, and what nobody placed still follows the receipts.
2. **Placard follows the map.** Its jars are grouped by aisle, so that a jar has one place in the app.
3. **React Flow** (`@xyflow/react`, MIT) draws the map, in one module loaded with the screen, as ADR 0016
   does for Recharts. Phones only consult the map: rearranging takes a wide screen, an exception to
   "phone first" (ADR 0006).

## Model
- `aisle`: a name, unique whatever the case and accents, and a place on the map (column, rank in it).
- `item.aisle`: the aisle of a family, empty until someone places it. A product has no aisle of its own:
  it stands where its family stands.
- A family nobody placed stands in the aisle named like its computed department, if there is one, else in
  the reserve.
- Receipts keep their departments: spending, the rail and the receipts do not change.

## The screen
"Plan du magasin", `/administration/plan`, opened from Administration.
- **The shop**: aisles in columns, seen from above. An aisle is a long unit with a cobalt edge and its
  name at its end. Its families are bays along it, each with its name. A product is the lid of a jar
  seen from above, in the colour its family has in Placard, with its name.
- **The reserve**, along one side: a crate per computed department, then "Sans rayon", with the families
  nobody placed.
- Zoom changes what is written: aisles from afar, then families, then products.
- A panel on the right shows what is selected, and does the same moves without dragging.
- **Under 1024 px wide**, the map is read only. The reserve is under the shop, and the panel at the bottom
  of the screen: it gives the family and the aisle of the product touched, with a link to Produit.

| Drag | Onto | Result |
|---|---|---|
| a product | a family | it joins this family |
| a product | an aisle, outside its families | a new family there, after asking its name |
| a family | an aisle | the family stands in this aisle |
| a family | an empty place of the shop | a new aisle, after asking its name |
| a crate | an aisle, or an empty place | the same, for all its families |
| an aisle | another place of the shop | the aisle moves, with its families |

## Acceptance criteria
1. The map shows every aisle, every family and the products followed in each. Families that left the
   habits are there, faded.
2. Without any aisle, everything is in the reserve and a sentence tells how to start. Nothing has to be
   placed for the rest of the app to work.
3. Each move of the table is saved when dropped and is still there after a reload. A drop anywhere else
   changes nothing.
4. While dragging, the place that would receive is highlighted, and says in words what would happen.
5. A failed move puts everything back as it was and says so.
6. After a move, "Annuler" undoes it, including a family or an aisle it created or deleted.
7. A product that changes family takes its labels, purchases and prices along. Stock, rhythm and usual
   product of both families are computed again. Signals stay with the family they were given to.
8. When the list asks for the product moved, the entry stays on its family and asks for its usual product.
9. A family left without product is deleted under the rule of `POST /labels/forget`. Its aisle does not
   count as something a person put in it.
10. A new family or aisle cannot take a name already used: the screen says which one has it. The name of a
    family is suggested from the product, as in Ranger.
11. An aisle can be renamed. It can be deleted once empty, never otherwise.
12. An aisle keeps its place when products or other aisles are added: at most, it slides down its column.
13. Placard groups the jars by aisle, else by department as today, in the same order as today.
14. On a wide screen, every move can be done from the panel with the keyboard alone.
15. The map moves with the mouse and zooms with the wheel. "Tout voir" shows the whole shop. It stays
    fluid with 500 products.
16. Under 1024 px wide, down to 390 px, one finger moves the map, two fingers zoom, and a tap on a product
    shows its family and its aisle. Nothing can be moved, renamed or deleted, by touch or from the panel,
    and a sentence says that rearranging takes a wider screen. The page itself does not scroll sideways.
17. The other screens do not load the drawing library.

## API
- `GET /aisles`, `POST /aisles`, `PATCH /aisles/{id}` (name, place), `DELETE /aisles/{id}`.
- `POST /items/place`: families to an aisle, existing or new, all or nothing.
- `POST /products/{id}/move`: to a family, existing or new in an aisle, all or nothing.
- `GET /pantry` also gives the aisle of each family.

## Out of scope
Rearranging on a phone, the real plan of a shop or one map per shop, stock levels on the map, moving several products
at once, merging two families, renaming a product, sorting labels from the map, 3D.
