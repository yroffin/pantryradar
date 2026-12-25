import type { Aisle, ChosenAisle, PantryShelf, StockProposal, WaitingFamily } from '../api/client'
import { fold } from './names'

// What a person makes of the proposal of the server, and the map it gives. Pure functions.

/** What a person changed. Everything is ticked at first, in the aisle proposed. */
export interface Choices {
  /** The families left out, by ID. */
  left: ReadonlySet<string>
  /** The name of the aisle chosen for a family, by its ID. A name, since an aisle to create has no ID. */
  aisles: Readonly<Record<string, string>>
}
export const noChoice: Choices = { left: new Set(), aisles: {} }

/** An aisle with what it would receive. Without ID, it would be created. */
export interface Group { aisle: Aisle; families: WaitingFamily[] }

/** The aisles a family may go to: those of the household, then those proposed. */
export function aislesToChoose(proposal: StockProposal, aisles: Aisle[]): Aisle[] {
  const added = proposal.aisles.filter((p) => p.id === '' && !aisles.some((a) => fold(a.name) === fold(p.name)))
  return [...aisles, ...added.map(({ id, name, column, rank }) => ({ id, name, column, rank }))]
}

/** The aisles that would receive something, as corrected. A choice whose aisle is gone gives way to the proposal. */
export function groupsOf(proposal: StockProposal, aisles: Aisle[], choices: Choices): Group[] {
  const all = aislesToChoose(proposal, aisles)
  const held = new Map<Aisle, WaitingFamily[]>(all.map((a) => [a, []]))
  const named = (name: string) => all.find((a) => fold(a.name) === fold(name))
  for (const p of proposal.aisles) {
    for (const family of p.families) {
      const to = named(choices.aisles[family.itemId] ?? p.name) ?? named(p.name)
      if (to) held.get(to)?.push(family)
    }
  }
  return [...held].filter(([, families]) => families.length > 0)
    .map(([aisle, families]) => ({ aisle, families: families.sort((a, b) => a.name.localeCompare(b.name, 'fr')) }))
}

/** What the tap would write: the families ticked. The new aisles that receive nothing leave no empty column. */
export function chosenOf(groups: Group[], { left }: Choices): ChosenAisle[] {
  const chosen = groups.map(({ aisle, families }) => ({ ...aisle, itemIds: families.filter((f) => !left.has(f.itemId)).map((f) => f.itemId) }))
    .filter((a) => a.itemIds.length > 0)
  return closedUp(chosen, groups)
}

function closedUp(chosen: ChosenAisle[], groups: Group[]): ChosenAisle[] {
  const first = Math.min(...groups.filter((g) => g.aisle.id === '').map((g) => g.aisle.column))
  const columns = [...new Set(chosen.filter((a) => a.id === '').map((a) => a.column))].sort((a, b) => a - b)
  const ranks = new Map<number, number>()
  return chosen.map((a) => {
    if (a.id !== '') return a
    const column = first + columns.indexOf(a.column)
    const rank = ranks.get(column) ?? 0
    ranks.set(column, rank + 1)
    return { ...a, column, rank }
  })
}

/** The ID of an aisle to create, on the map only. */
const drawnId = (a: ChosenAisle) => a.id || `new:${a.name}`

/** The shop as it would be, with what comes in: the IDs of its new aisles, of those that receive, and of the families. */
export function preview(aisles: Aisle[], shelves: PantryShelf[], chosen: ChosenAisle[]) {
  const to = new Map(chosen.flatMap((a) => a.itemIds.map((itemId) => [itemId, a] as const)))
  const added = chosen.filter((a) => a.id === '')
  return {
    aisles: [...aisles, ...added.map((a) => ({ id: drawnId(a), name: a.name, column: a.column, rank: a.rank }))],
    shelves: shelves.map((s) => {
      const a = to.get(s.item.id)
      return a ? { ...s, aisleId: drawnId(a), aisle: a.name } : s
    }),
    coming: {
      created: new Set(added.map(drawnId)),
      receiving: new Set(chosen.map(drawnId)),
      families: new Set(to.keys()),
    },
  }
}

/** What the map marks while a proposal is shown. */
export type Coming = ReturnType<typeof preview>['coming']
