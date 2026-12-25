import { describe, expect, it } from 'vitest'
import type { PantryShelf, Status } from '../api/client'
import { byDepartment } from './departments'

const jar = (name: string, department: string, status: Status = 'ok'): PantryShelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status, unitDays: 0, daysLeft: 0, level: 0,
  lastPurchase: '', purchases: 0, onList: false, review: false, products: [], department, aisleId: '', aisle: '', placed: false,
})
const names = (jars: PantryShelf[]) => byDepartment(jars).map((d) => [d.name, ...d.shelves.map((s) => s.item.name)])

describe('the jars by department', () => {
  it('go in alphabetical order, those without department last, each once', () => {
    expect(names([jar('miel', ''), jar('lait', 'LAITS ET DERIVES'), jar('café', 'EPICERIE SUCREE')])).toEqual([
      ['EPICERIE SUCREE', 'café'], ['LAITS ET DERIVES', 'lait'], ['', 'miel'],
    ])
  })
  it('keep the order received in a department', () => {
    expect(names([jar('lait', 'A', 'low'), jar('beurre', 'A'), jar('crème', 'A', 'unknown')])).toEqual([['A', 'lait', 'beurre', 'crème']])
  })
  it('leave out what is forgotten, and its heading with it', () => {
    expect(names([jar('lait', 'A'), jar('sel', 'A', 'forgotten'), jar('riz', 'B', 'forgotten')])).toEqual([['A', 'lait']])
  })
  it('stand in the aisle of the map first', () => {
    const placed = (j: PantryShelf, aisle: string) => ({ ...j, aisle, aisleId: aisle })
    expect(names([placed(jar('miel', ''), 'épicerie'), jar('sel', 'EPICES'), placed(jar('lait', 'LAITS'), 'crémerie'), placed(jar('riz', 'RIZ'), 'épicerie')])).toEqual([
      ['crémerie', 'lait'], ['épicerie', 'miel', 'riz'], ['EPICES', 'sel'],
    ])
  })
  it('are nothing in an empty pantry', () => {
    expect(byDepartment([])).toEqual([])
  })
})
