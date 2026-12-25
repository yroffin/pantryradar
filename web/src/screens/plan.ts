import type { Aisle, PantryShelf } from '../api/client'

// Where everything stands on the map, and what a drop means. Pure functions: the map only draws.

export interface Point { x: number; y: number }
export interface Rect extends Point { width: number; height: number }

type Product = PantryShelf['products'][number]
/** A product: its pack and its name. Its place is in its bay. */
export interface Lid extends Point { product: Product }
/** A family. Its place is in its block. */
export interface Bay extends Rect { shelf: PantryShelf; lids: Lid[] }
interface Holder extends Rect {
  id: string
  bays: Bay[]
  /** How far down each shelf is, under the products. */
  boards: number[]
}
export interface AisleBlock extends Holder { kind: 'aisle'; aisle: Aisle }
/** The families of a department that nobody placed. */
export interface CrateBlock extends Holder { kind: 'crate'; department: string }
export type Block = AisleBlock | CrateBlock

export interface Plan {
  blocks: Block[]
  /** The ground of the shop, where an aisle can be put. */
  floor: Rect
  columns: number
  reserve: Rect
}

/** What is selected or dragged, by its ID. */
export interface Piece { kind: 'product' | 'family' | 'crate' | 'aisle'; id: string }

export type Target =
  | { kind: 'family'; itemId: string }
  | { kind: 'aisle'; aisleId: string }
  | { kind: 'newFamily'; aisleId: string }
  | { kind: 'place'; column: number; rank: number }

/** From top to bottom: the pack, its shelf, the name of the family, the one of the product. */
export const packRow = 80
export const familyRow = 30
export const tile = { width: 84, height: packRow + familyRow + 38 }
/** The name of an aisle or crate, above its families. */
export const title = 60
/** From afar, the names under the products are hidden: the packs take their place, and leave more to the title. */
export const farDrop = 48
export const inner = 14
const bayPad = 10
const gap = 24
const between = 8
const aisleWidth = 6 * tile.width + 2 * bayPad + 2 * inner
const crateWidth = 2 * tile.width + 2 * bayPad + 2 * inner
const emptyBlock = 150
const step = aisleWidth + gap
/** Side by side in the reserve, on the widest screen. */
const mostCrates = 40

const byName = <T extends { name: string }>(a: T, b: T) => a.name.localeCompare(b.name, 'fr')

/** Families side by side, in rows. By name: a purchase must not move them. */
function pack(shelves: PantryShelf[], left: number, top: number, width: number): { bays: Bay[]; boards: number[]; bottom: number } {
  const most = Math.floor((width - 2 * bayPad) / tile.width)
  const bays: Bay[] = []
  const boards: number[] = []
  let [x, y, row] = [left, top, 0]
  const close = () => {
    for (let at = y; at < y + row; at += tile.height) boards.push(at + packRow)
  }
  for (const shelf of [...shelves].sort((a, b) => byName(a.item, b.item))) {
    const perRow = Math.min(Math.max(shelf.products.length, 1), most)
    const size = {
      width: perRow * tile.width + 2 * bayPad,
      height: Math.max(Math.ceil(shelf.products.length / perRow), 1) * tile.height,
    }
    if (x > left && x + size.width > left + width) {
      close()
      ;[x, y, row] = [left, y + row + between, 0]
    }
    const lids = [...shelf.products].sort(byName).map((product, i) => ({
      product, x: bayPad + (i % perRow) * tile.width, y: Math.floor(i / perRow) * tile.height,
    }))
    bays.push({ shelf, x, y, ...size, lids })
    x += size.width + between
    row = Math.max(row, size.height)
  }
  close()
  return { bays, boards, bottom: y + row }
}

/** The crates of the reserve in columns, from its corner. Those without department take the whole width. */
function stack(crates: Map<string, PantryShelf[]>, columns: number): { blocks: CrateBlock[]; width: number; height: number } {
  const reserveWidth = Math.max(columns * (crateWidth + gap) - gap, 0)
  const tops = Array.from({ length: columns }, () => 0)
  const blocks: CrateBlock[] = []
  for (const department of [...crates.keys()].sort((a, b) => Number(a === '') - Number(b === '') || a.localeCompare(b, 'fr'))) {
    const wide = department === ''
    const top = wide ? Math.max(...tops) : Math.min(...tops)
    const column = wide ? 0 : tops.indexOf(top)
    const width = wide ? reserveWidth : crateWidth
    const { bays, boards, bottom } = pack(crates.get(department) ?? [], inner, title, width - 2 * inner)
    const height = bottom + inner
    blocks.push({ kind: 'crate', id: `crate:${department}`, department, bays, boards, x: column * (crateWidth + gap), y: top, width, height })
    if (wide) tops.fill(top + height + gap)
    else tops[column] = top + height + gap
  }
  return { blocks, width: reserveWidth, height: Math.max(...tops, gap) - gap }
}

/** Draws the map: the shop, and the reserve on its left, or under it when the screen is narrow. `ratio`: how many
 *  times wider than high the screen is. The reserve takes the shape that shows everything the largest. */
export function drawPlan(aisles: Aisle[], shelves: PantryShelf[], reserveUnder = false, ratio = 1): Plan {
  const blocks: Block[] = []
  const bottoms = new Map<number, number>()
  for (const aisle of [...aisles].sort((a, b) => a.column - b.column || a.rank - b.rank)) {
    const y = bottoms.get(aisle.column) ?? 0
    const { bays, boards, bottom } = pack(shelves.filter((s) => s.aisleId === aisle.id), inner, title, aisleWidth - 2 * inner)
    const height = Math.max(bottom + inner, emptyBlock)
    blocks.push({ kind: 'aisle', id: aisle.id, aisle, bays, boards, x: aisle.column * step, y, width: aisleWidth, height })
    bottoms.set(aisle.column, y + height + gap)
  }
  // One free column at least, and room under the longest.
  const columns = Math.max(3, ...aisles.map((a) => a.column + 2))
  const floor = { x: 0, y: 0, width: columns * step - gap, height: Math.max(480, ...[...bottoms.values()].map((b) => b + emptyBlock + gap)) }

  const crates = new Map<string, PantryShelf[]>()
  for (const s of shelves) if (!s.aisleId) crates.set(s.department, [...(crates.get(s.department) ?? []), s])
  // As wide as the shop under it; beside it, about as high as wide, then wider as long as everything is seen larger.
  // Those without department take the whole width, that must not be the one of a single crate.
  const least = crates.has('') ? 3 : 1
  const start = crates.size === 0 ? 0 : Math.max(least, Math.min(6, reserveUnder ? crates.size : Math.ceil(Math.sqrt(crates.size))))
  const placed = (count: number): Plan => {
    const { blocks: held, width, height } = stack(crates, count)
    const origin = reserveUnder ? { x: 0, y: floor.height + 220 } : { x: -width - 140, y: 0 }
    return {
      blocks: [...blocks, ...held.map((b) => ({ ...b, x: origin.x + b.x, y: origin.y + b.y }))], columns, reserve: { ...origin, width, height },
      floor: reserveUnder ? floor : { ...floor, height: Math.max(floor.height, height) },
    }
  }
  const scale = (plan: Plan) => {
    const { width, height } = wholeOf(plan)
    return Math.min(ratio / width, 1 / height)
  }
  let best = placed(start)
  if (reserveUnder) return best
  for (let count = start + 1; count <= (crates.has('') ? mostCrates : Math.min(crates.size, mostCrates)); count++) {
    const wider = placed(count)
    if (scale(wider) > scale(best)) best = wider
  }
  return best
}

/** The largest size, in steps of 2, at which a name fits in full: a letter is about 0.6 as wide as high.
 *  `before`: what the icon in front of it takes, in letters. */
export function nameSize(name: string, width: number, height: number, most: number, before = 0): number {
  for (let size = most; size > 10; size -= 2) {
    const perLine = Math.floor(width / (size * 0.6) - before)
    let [lines, used, whole] = [1, 0, true]
    for (const { length } of name.split(' ')) {
      if (length > perLine) whole = false
      if (used > 0 && used + 1 + length > perLine) [lines, used] = [lines + 1, length]
      else used += length + (used > 0 ? 1 : 0)
    }
    if (whole && lines * size * 1.1 <= height) return size
  }
  return 10
}

/** The size of the name of a family, so that its longest word stays whole beside the icon. */
export function familySize(name: string, width: number, most: number): number {
  const longest = Math.max(...name.split(' ').map((word) => word.length))
  return Math.max(10, Math.min(most, Math.floor(width / (longest * 0.55 + 1.4))))
}

/** Everything there is to see, with the titles above. */
export function wholeOf({ floor, reserve }: Plan): Rect {
  const [x, y] = [Math.min(floor.x, reserve.x) - 60, Math.min(floor.y, reserve.y) - 150]
  return { x, y, width: Math.max(floor.x + floor.width, reserve.x + reserve.width) + 60 - x, height: Math.max(floor.y + floor.height, reserve.y + reserve.height) + 60 - y }
}

const holds = (r: Rect, p: Point) => p.x >= r.x && p.x < r.x + r.width && p.y >= r.y && p.y < r.y + r.height
const within = (block: Rect, r: Rect): Rect => ({ x: block.x + r.x, y: block.y + r.y, width: r.width, height: r.height })

/** What a piece is, with the block and the bay where it stands. */
export function find(plan: Plan, piece: Piece): { block: Block; bay?: Bay; lid?: Lid } | undefined {
  for (const block of plan.blocks) {
    if (piece.kind === block.kind && piece.id === block.id) return { block }
    for (const bay of block.bays) {
      if (piece.kind === 'family' && bay.shelf.item.id === piece.id) return { block, bay }
      const lid = piece.kind === 'product' ? bay.lids.find((l) => l.product.id === piece.id) : undefined
      if (lid) return { block, bay, lid }
    }
  }
  return undefined
}

export function rectOf(plan: Plan, piece: Piece): Rect | undefined {
  const found = find(plan, piece)
  if (!found) return undefined
  const { block, bay, lid } = found
  if (!bay) return block
  const at = within(block, bay)
  return lid ? within(at, { x: lid.x, y: lid.y, ...tile }) : at
}

const aislesOf = (plan: Plan, column: number, except = '') =>
  plan.blocks.filter((b): b is AisleBlock => b.kind === 'aisle' && b.aisle.column === column && b.id !== except)

/** What dropping a piece here would do. Nothing when it would change nothing. */
export function dropAt(plan: Plan, piece: Piece, at: Point): Target | undefined {
  const from = find(plan, piece)
  if (!from) return undefined
  const under = plan.blocks.find((b) => holds(b, at))
  if (piece.kind === 'product') {
    const bay = under?.bays.find((b) => holds(within(under, b), at))
    if (bay) return bay === from.bay ? undefined : { kind: 'family', itemId: bay.shelf.item.id }
    return under?.kind === 'aisle' ? { kind: 'newFamily', aisleId: under.id } : undefined
  }
  if (piece.kind !== 'aisle' && under) {
    return under.kind === 'aisle' && under.id !== from.block.id ? { kind: 'aisle', aisleId: under.id } : undefined
  }
  if (!holds(plan.floor, at)) return undefined
  const column = Math.min(Math.floor(at.x / step), plan.columns - 1)
  const rank = aislesOf(plan, column, piece.id).filter((b) => b.y + b.height / 2 < at.y).length
  if (from.block.kind === 'aisle' && piece.kind === 'aisle' && from.block.aisle.column === column && from.block.aisle.rank === rank) return undefined
  return { kind: 'place', column, rank }
}

/** What to light up while dragging: what receives, or the free place. */
export function targetRect(plan: Plan, target: Target, dragged = ''): Rect | undefined {
  if (target.kind === 'family') return rectOf(plan, { kind: 'family', id: target.itemId })
  if (target.kind !== 'place') return rectOf(plan, { kind: 'aisle', id: target.aisleId })
  const there = aislesOf(plan, target.column, dragged)
  const next = there[target.rank]
  const x = target.column * step
  if (next) return { x, y: next.y - gap + 4, width: aisleWidth, height: gap - 8 }
  const last = there.at(-1)
  return { x, y: last ? last.y + last.height + gap : 0, width: aisleWidth, height: emptyBlock }
}

/** The last column of the shop, always empty. */
export const freeColumn = ({ floor }: Plan): Rect => ({ x: floor.width - aisleWidth, y: 0, width: aisleWidth, height: floor.height })

/** Where a new aisle goes when nobody shows the place: under the shortest of the columns in use. */
export function freePlace(plan: Plan): { column: number; rank: number } {
  const columns = Array.from({ length: Math.max(3, plan.columns - 1) }, (_, column) => {
    const there = aislesOf(plan, column)
    const last = there.at(-1)
    return { column, rank: there.length, bottom: last ? last.y + last.height : 0 }
  })
  const { column, rank } = columns.reduce((best, c) => (c.bottom < best.bottom ? c : best))
  return { column, rank }
}

/** The families a piece moves with it. */
export const familiesOf = (plan: Plan, piece: Piece): PantryShelf[] => {
  const found = find(plan, piece)
  if (!found) return []
  return found.bay ? [found.bay.shelf] : found.block.bays.map((b) => b.shelf)
}
