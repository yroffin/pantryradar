import type { PantryShelf } from '../api/client'

/** The jars to show on shelves, by department in alphabetical order, those without one last. In a
 *  department they keep their order: what runs out first, then those without rhythm. */
export function byDepartment(shelves: PantryShelf[]): { name: string; shelves: PantryShelf[] }[] {
  const groups = new Map<string, PantryShelf[]>()
  for (const s of shelves) {
    if (s.status === 'forgotten') continue
    groups.set(s.department, [...(groups.get(s.department) ?? []), s])
  }
  return [...groups]
    .map(([name, jars]) => ({ name, shelves: jars }))
    .sort((a, b) => Number(a.name === '') - Number(b.name === '') || a.name.localeCompare(b.name, 'fr'))
}
