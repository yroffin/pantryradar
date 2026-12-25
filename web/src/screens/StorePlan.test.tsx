import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import app from '../App.tsx?raw'
import map from '../ui/StoreMap.tsx?raw'
import screen from './StorePlan.tsx?raw'
import type { Aisle, PantryShelf } from '../api/client'
import { t } from '../i18n'
import { drawPlan, type Piece } from './plan'
import { Details } from './StorePlan'

const milk: PantryShelf = {
  item: { id: 'm', name: 'lait', kind: 'cyclic', manualDays: 0 }, status: 'ok', unitDays: 0, daysLeft: 0, level: 0, lastPurchase: '', purchases: 1,
  onList: false, review: false, products: [{ id: 'p', name: 'lait 1l', family: 'lait' }], department: 'LAITS', aisleId: 'a', aisle: 'crémerie', placed: true,
}
const water: PantryShelf = { ...milk, item: { ...milk.item, id: 'w', name: 'eau' }, products: [], department: 'EAUX', aisleId: '', aisle: '', placed: false }
const aisles: Aisle[] = [{ id: 'a', name: 'crémerie', column: 0, rank: 0 }, { id: 'b', name: 'cave', column: 0, rank: 1 }]
const plan = drawPlan(aisles, [milk, water])

const panel = (piece: Piece, editable = true) => renderToStaticMarkup(
  <QueryClientProvider client={new QueryClient()}>
    <MemoryRouter><Details plan={plan} aisles={aisles} shelves={[milk, water]} piece={piece} editable={editable} busy={false} onMove={() => {}} onWrite={() => {}} /></MemoryRouter>
  </QueryClientProvider>,
)

describe('the panel of the map', () => {
  it('does every move without dragging', () => {
    const product = panel({ kind: 'product', id: 'p' })
    expect(product).toContain(t.plan.toFamily)
    expect(product).toContain('<option value="w">eau</option>')
    expect(product).not.toContain('<option value="m">')
    expect(product).toContain(t.plan.toNewFamily)
    for (const piece of [{ kind: 'family', id: 'w' }, { kind: 'crate', id: 'crate:EAUX' }] as const) {
      expect(panel(piece)).toContain(t.plan.toAisle)
      expect(panel(piece)).toContain(t.plan.toNewAisle)
    }
    expect(panel({ kind: 'aisle', id: 'a' })).toContain(t.plan.moveAisle)
    expect(panel({ kind: 'aisle', id: 'a' })).toContain(t.plan.rename)
  })
  it('marks what is selected, then the levels around it', () => {
    const icons = (piece: Piece) => [...panel(piece, false).matchAll(/data-icon="(\w+)"/g)].map((m) => m[1])
    expect(icons({ kind: 'aisle', id: 'a' })).toEqual(['aisle', 'family', 'product'])
    expect(icons({ kind: 'family', id: 'm' })).toEqual(['family', 'aisle'])
    expect(icons({ kind: 'product', id: 'p' })).toEqual(['product', 'family', 'aisle'])
    // Its title has none: it is not an aisle yet.
    expect(icons({ kind: 'crate', id: 'crate:EAUX' })).toEqual(['family', 'product'])
    expect(panel({ kind: 'aisle', id: 'a' }, false)).toMatch(/1 famille<.*1 produit</)
  })
  it('marks the level each field asks for', () => {
    const product = panel({ kind: 'product', id: 'p' })
    expect(product).toMatch(/data-icon="family"(?:(?!data-icon).)*Déplacer vers la famille/)
    expect(product).toMatch(/data-icon="aisle"(?:(?!data-icon).)*En faire une famille du rayon/)
    expect(panel({ kind: 'family', id: 'w' })).toMatch(/data-icon="aisle"(?:(?!data-icon).)*Déplacer vers le rayon/)
    expect(panel({ kind: 'aisle', id: 'a' })).toMatch(/data-icon="aisle"(?:(?!data-icon).)*Nom du rayon/)
  })
  it('renames a family or an aisle, nothing else, and not on a phone', () => {
    const field = (name: string) => new RegExp(`<input[^>]*value="${name}"`)
    const family = panel({ kind: 'family', id: 'm' })
    expect(family).toMatch(/data-icon="family"(?:(?!data-icon).)*Nom de la famille/)
    expect(family).toMatch(field('lait'))
    // Nothing to save until the name changes.
    expect(family).toMatch(/<button type="submit"[^>]*disabled=""[^>]*>Renommer</)
    expect(panel({ kind: 'aisle', id: 'a' })).toMatch(field('crémerie'))
    for (const html of [panel({ kind: 'family', id: 'm' }, false), panel({ kind: 'product', id: 'p' }), panel({ kind: 'crate', id: 'crate:EAUX' })]) {
      expect(html).not.toContain(t.plan.rename)
    }
  })
  it('deletes only an empty aisle', () => {
    expect(panel({ kind: 'aisle', id: 'a' })).not.toContain(t.plan.deleteAisle)
    expect(panel({ kind: 'aisle', id: 'b' })).toContain(t.plan.deleteAisle)
  })
  it('only tells, on a phone', () => {
    const html = panel({ kind: 'product', id: 'p' }, false)
    expect(html).toContain('Crémerie')
    expect(html).toContain('href="/habitudes/m"')
    for (const piece of [{ kind: 'product', id: 'p' }, { kind: 'family', id: 'w' }, { kind: 'crate', id: 'crate:EAUX' }, { kind: 'aisle', id: 'b' }] as const) {
      expect(panel(piece, false)).not.toMatch(/<(button|select|input)/)
    }
  })
})

it('says what a drop would do', () => {
  expect(t.plan.would(plan, { kind: 'product', id: 'p' }, { kind: 'family', itemId: 'w' })).toBe('Mettre « lait 1l » dans la famille « eau »')
  expect(t.plan.would(plan, { kind: 'product', id: 'p' }, { kind: 'newFamily', aisleId: 'b' })).toBe('Faire de « lait 1l » une nouvelle famille du rayon « cave »')
  expect(t.plan.would(plan, { kind: 'crate', id: 'crate:EAUX' }, { kind: 'place', column: 1, rank: 0 })).toBe('Créer un rayon ici avec 1 famille')
  expect(t.plan.would(plan, { kind: 'aisle', id: 'a' }, { kind: 'place', column: 1, rank: 0 })).toBe('Déplacer le rayon « crémerie » ici')
})

it('draws the products as boxes: a jar is a whole family', () => {
  expect(map).toContain('<Pack ')
  expect(map).not.toMatch(/<(Full)?Jar /)
})

it('leaves the drawing library out of the other screens', () => {
  const sources = import.meta.glob<string>('../**/*.{ts,tsx}', { query: '?raw', import: 'default', eager: true })
  const users = Object.entries(sources).filter(([path, text]) => !path.includes('.test.') && text.includes("from '@xyflow/react'")).map(([path]) => path)
  expect(users).toEqual(['../ui/StoreMap.tsx'])
  expect(app + screen).not.toMatch(/import .* from '.*StoreMap'/)
})
