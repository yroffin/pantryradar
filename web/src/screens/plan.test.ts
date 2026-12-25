import { describe, expect, it } from 'vitest'
import type { Aisle, PantryShelf } from '../api/client'
import { drawPlan, dropAt, familiesOf, find, freeColumn, freePlace, familySize, packRow, nameSize, rectOf, targetRect, tile, title, wholeOf, type Piece, type Plan, type Rect } from './plan'

const family = (name: string, products: number, at: Partial<PantryShelf> = {}): PantryShelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status: 'ok', unitDays: 0, daysLeft: 0, level: 0, lastPurchase: '',
  purchases: 0, onList: false, review: false, department: 'EAUX', aisleId: '', aisle: '', placed: false,
  products: Array.from({ length: products }, (_, i) => ({ id: `${name}${i}`, name: `${name} ${i}`, family: name })), ...at,
})
const aisle = (id: string, column = 0, rank = 0): Aisle => ({ id, name: id, column, rank })
const inAisle = (id: string) => ({ aisleId: id, aisle: id, placed: true })

const plan = drawPlan([aisle('frais'), aisle('sec', 0, 1), aisle('cave', 1)], [
  family('lait', 2, inAisle('frais')), family('beurre', 9, inAisle('frais')), family('riz', 1, { ...inAisle('sec'), status: 'forgotten' }),
  family('eau', 1), family('sirop', 0), family('miel', 1, { department: '' }),
])
const rect = (p: Plan, piece: Piece): Rect => {
  const r = rectOf(p, piece)
  if (!r) throw new Error(`no ${piece.id}`)
  return r
}
const middle = (r: Rect) => ({ x: r.x + r.width / 2, y: r.y + r.height / 2 })
/** Above the families of an aisle, on its name. */
const edge = (id: string) => { const r = rect(plan, { kind: 'aisle', id }); return { x: r.x + 5, y: r.y + 5 } }

describe('the map', () => {
  it('shows every aisle, family and product once, forgotten ones too', () => {
    expect(plan.blocks.map((b) => [b.id, ...b.bays.map((bay) => `${bay.shelf.item.name} ${bay.lids.length}`)])).toEqual([
      ['frais', 'beurre 9', 'lait 2'], ['sec', 'riz 1'], ['cave'], ['crate:EAUX', 'eau 1', 'sirop 0'], ['crate:', 'miel 1'],
    ])
  })
  it('never draws two things at the same place, and keeps each in what holds it', () => {
    const many = drawPlan(Array.from({ length: 9 }, (_, i) => aisle(`a${i}`, i % 3, Math.floor(i / 3))),
      Array.from({ length: 80 }, (_, i) => family(`f${i}`, i % 14, i % 2 ? inAisle(`a${i % 9}`) : { department: i % 3 ? `D${i % 11}` : '' })))
    const apart = (all: Rect[]) => all.every((a, i) => all.slice(i + 1).every((b) =>
      a.x + a.width <= b.x || b.x + b.width <= a.x || a.y + a.height <= b.y || b.y + b.height <= a.y))
    expect(apart(many.blocks)).toBe(true)
    for (const block of many.blocks) {
      expect(apart(block.bays)).toBe(true)
      for (const b of block.bays) expect(b.x + b.width <= block.width && b.y + b.height <= block.height).toBe(true)
    }
  })
  it('keeps the name of an aisle or crate clear of the products', () => {
    for (const block of plan.blocks) for (const bay of block.bays) expect(bay.y).toBeGreaterThanOrEqual(title)
  })
  it('puts a shelf under every row of products', () => {
    for (const block of plan.blocks) {
      const feet = new Set(block.bays.flatMap((bay) => bay.lids.map((lid) => bay.y + lid.y + packRow)))
      expect([...feet].filter((y) => !block.boards.includes(y))).toEqual([])
    }
    // Nine products of one family, six to a shelf, then the other family.
    expect(plan.blocks[0]?.boards).toHaveLength(3)
  })
  it('is no larger than what it holds, with a free column to drop on', () => {
    const free = freeColumn(plan)
    expect(free.x + free.width).toBe(plan.floor.width)
    expect(plan.blocks.filter((b) => b.kind === 'aisle' && b.x + b.width > free.x)).toEqual([])
    const crates = (n: number) => drawPlan([], Array.from({ length: n }, (_, i) => family(`f${i}`, 1, { department: `D${i}` }))).reserve
    expect(crates(1).width).toBeLessThan(crates(4).width)
    expect(crates(1).height).toBeLessThan(crates(4).height)
    expect(crates(0).width).toBe(0)
  })
  it('gives the reserve the shape of the screen, to show everything as large as possible', () => {
    const many = Array.from({ length: 120 }, (_, i) => family(`f${i}`, 1 + (i % 4), { department: i % 3 ? `D${i % 40}` : '' }))
    const on = (ratio: number) => {
      const whole = wholeOf(drawPlan([], many, false, ratio))
      return { shape: whole.width / whole.height, scale: Math.min(ratio / whole.width, 1 / whole.height) }
    }
    expect(on(2.5).shape).toBeGreaterThan(on(1).shape)
    // Most of the width of a computer is used.
    for (const ratio of [1.5, 2, 2.5]) expect(on(ratio).shape / ratio).toBeGreaterThan(0.8)
    // What needs little room does not spread.
    const few = [family('eau', 1), family('sel', 1, { department: 'SEL' })]
    expect(drawPlan([], few, false, 3).reserve).toEqual(drawPlan([], few).reserve)
    // The aisles stay where the household put them.
    const shop = (ratio: number) => drawPlan([aisle('a'), aisle('b', 1)], many, false, ratio).blocks.filter((b) => b.kind === 'aisle')
    expect(shop(2.5)).toEqual(shop(1))
  })
  it('writes a name in full, smaller when it is long', () => {
    expect(nameSize('Frais', 500, 100, 96)).toBeGreaterThan(nameSize('Produits laitiers et dérivés', 500, 100, 96))
    // The longest word is never cut.
    expect(nameSize('Surgelés', 8 * tile.width, 100, 28)).toBe(28)
    expect(8 * 0.6 * nameSize('Surgelés', 100, 100, 96)).toBeLessThanOrEqual(100)
  })
  it('leaves room for the icon of an aisle and of a family', () => {
    expect(nameSize('Produits laitiers', 300, 60, 40, 2.5)).toBeLessThan(nameSize('Produits laitiers', 300, 60, 40))
    // Under one jar: a short name keeps its size, a long word stays whole.
    const width = tile.width + 12
    expect(familySize('lait', width, 18)).toBe(18)
    for (const name of ['roquefort', 'champignons de paris']) {
      const size = familySize(name, width, 18)
      expect(size).toBeLessThan(18)
      expect(size * (1.4 + 0.55 * (name.split(' ')[0] ?? '').length)).toBeLessThanOrEqual(width)
    }
  })
  it('keeps the place of the other columns when an aisle grows', () => {
    const before = drawPlan([aisle('a'), aisle('b', 0, 1), aisle('c', 1)], [])
    const after = drawPlan([aisle('a'), aisle('b', 0, 1), aisle('c', 1)], [family('lait', 40, inAisle('a'))])
    const at = (p: Plan, id: string) => rect(p, { kind: 'aisle', id })
    expect(at(after, 'c')).toEqual(at(before, 'c'))
    expect(at(after, 'a')).toMatchObject({ x: 0, y: 0 })
    expect(at(after, 'b').x).toBe(at(before, 'b').x)
    expect(at(after, 'b').y).toBeGreaterThan(at(before, 'b').y)
  })
  it('puts the reserve beside the shop, or under it', () => {
    expect(plan.reserve.x + plan.reserve.width).toBeLessThan(0)
    const narrow = drawPlan([], [family('eau', 1)], true)
    expect(narrow.reserve.y).toBeGreaterThan(narrow.floor.height)
    for (const p of [plan, narrow]) {
      const whole = wholeOf(p)
      for (const r of [p.floor, p.reserve, ...p.blocks]) expect(r.x >= whole.x && r.y >= whole.y && r.x + r.width <= whole.x + whole.width && r.y + r.height <= whole.y + whole.height).toBe(true)
    }
  })
})

describe('a drop', () => {
  const butter: Piece = { kind: 'product', id: 'beurre0' }
  const drop = (piece: Piece, at: { x: number; y: number }) => dropAt(plan, piece, at)
  it('puts a product in a family, wherever it stands', () => {
    expect(drop(butter, middle(rect(plan, { kind: 'family', id: 'riz' })))).toEqual({ kind: 'family', itemId: 'riz' })
    expect(drop(butter, middle(rect(plan, { kind: 'family', id: 'miel' })))).toEqual({ kind: 'family', itemId: 'miel' })
  })
  it('makes a family of a product put in an aisle, even its own', () => {
    expect(drop(butter, edge('cave'))).toEqual({ kind: 'newFamily', aisleId: 'cave' })
    expect(drop(butter, edge('frais'))).toEqual({ kind: 'newFamily', aisleId: 'frais' })
  })
  it('puts a family or a crate in an aisle, or in a new one', () => {
    for (const piece of [{ kind: 'family', id: 'eau' }, { kind: 'crate', id: 'crate:EAUX' }] as const) {
      expect(drop(piece, edge('cave'))).toEqual({ kind: 'aisle', aisleId: 'cave' })
      expect(drop(piece, { x: plan.floor.width - 10, y: 10 })).toEqual({ kind: 'place', column: 2, rank: 0 })
      expect(drop(piece, { x: 10, y: rect(plan, { kind: 'aisle', id: 'sec' }).y - 5 })).toEqual({ kind: 'place', column: 0, rank: 1 })
    }
  })
  it('moves an aisle', () => {
    expect(drop({ kind: 'aisle', id: 'cave' }, { x: 10, y: 1 })).toEqual({ kind: 'place', column: 0, rank: 0 })
    expect(drop({ kind: 'aisle', id: 'frais' }, { x: 10, y: plan.floor.height - 1 })).toEqual({ kind: 'place', column: 0, rank: 1 })
  })
  it('changes nothing anywhere else', () => {
    const nowhere = { x: plan.floor.width + 500, y: 50 }
    for (const kind of [butter, { kind: 'family', id: 'eau' }, { kind: 'crate', id: 'crate:' }, { kind: 'aisle', id: 'sec' }] as Piece[]) {
      expect(drop(kind, nowhere)).toBeUndefined()
      expect(drop(kind, { x: plan.reserve.x - 50, y: 0 })).toBeUndefined()
    }
    expect(drop(butter, middle(rect(plan, { kind: 'family', id: 'beurre' })))).toBeUndefined() // where it is
    expect(drop(butter, { x: plan.floor.width - 10, y: 10 })).toBeUndefined()
    expect(drop({ kind: 'family', id: 'lait' }, edge('frais'))).toBeUndefined()
    expect(drop({ kind: 'family', id: 'lait' }, middle(rect(plan, { kind: 'crate', id: 'crate:' })))).toBeUndefined()
    expect(drop({ kind: 'aisle', id: 'frais' }, { x: 10, y: 1 })).toBeUndefined()
  })
  it('lights up what receives', () => {
    expect(targetRect(plan, { kind: 'newFamily', aisleId: 'cave' })).toMatchObject(rect(plan, { kind: 'aisle', id: 'cave' }))
    const between = targetRect(plan, { kind: 'place', column: 0, rank: 1 })
    expect(between?.y).toBeLessThan(rect(plan, { kind: 'aisle', id: 'sec' }).y)
    expect(targetRect(plan, { kind: 'place', column: 2, rank: 0 })).toMatchObject({ y: 0 })
  })
})

it('finds a free place, and the families of a piece', () => {
  expect(freePlace(plan)).toEqual({ column: 2, rank: 0 })
  expect(familiesOf(plan, { kind: 'crate', id: 'crate:EAUX' }).map((s) => s.item.id)).toEqual(['eau', 'sirop'])
  expect(familiesOf(plan, { kind: 'product', id: 'lait1' }).map((s) => s.item.id)).toEqual(['lait'])
  expect(find(plan, { kind: 'family', id: 'ghost' })).toBeUndefined()
})
