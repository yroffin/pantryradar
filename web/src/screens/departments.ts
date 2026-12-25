import type { PantryShelf } from '../api/client'

/** The jars to show on shelves, by aisle of the map, else by department, in alphabetical order, those
 *  without any last. In one place they keep their order: what runs out first, then those without rhythm. */
export function byDepartment(shelves: PantryShelf[]): { name: string; shelves: PantryShelf[] }[] {
  const groups = new Map<string, PantryShelf[]>()
  for (const s of shelves) {
    if (s.status === 'forgotten') continue
    const place = s.aisle || s.department
    groups.set(place, [...(groups.get(place) ?? []), s])
  }
  return [...groups]
    .map(([name, jars]) => ({ name, shelves: jars }))
    .sort((a, b) => Number(a.name === '') - Number(b.name === '') || a.name.localeCompare(b.name, 'fr'))
}
