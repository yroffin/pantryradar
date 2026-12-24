import { describe, expect, it } from 'vitest'
import type { PantryShelf, Status } from '../api/client'
import { byDepartment } from './departments'

const jar = (name: string, department: string, status: Status = 'ok'): PantryShelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status, unitDays: 0, daysLeft: 0, level: 0,
  lastPurchase: '', purchases: 0, onList: false, review: false, products: [], department,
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
  it('are nothing in an empty pantry', () => {
    expect(byDepartment([])).toEqual([])
  })
})
