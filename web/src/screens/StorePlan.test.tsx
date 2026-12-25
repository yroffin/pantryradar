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

const panel = (piece: Piece, editable = true, client = new QueryClient()) => renderToStaticMarkup(
  <QueryClientProvider client={client}>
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
  it('goes from the aisle down to what is selected, each with its icon', () => {
    const icons = (piece: Piece) => [...panel(piece, false).matchAll(/data-icon="(\w+)"/g)].map((m) => m[1])
    expect(icons({ kind: 'aisle', id: 'a' })).toEqual(['aisle', 'family', 'product'])
    expect(icons({ kind: 'family', id: 'm' })).toEqual(['aisle', 'family'])
    expect(icons({ kind: 'product', id: 'p' })).toEqual(['aisle', 'family', 'product', 'label'])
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
  it('renames a product, a family or an aisle, not a crate, and not on a phone', () => {
    const field = (name: string) => new RegExp(`<input[^>]*value="${name}"`)
    const family = panel({ kind: 'family', id: 'm' })
    expect(family).toMatch(/data-icon="family"(?:(?!data-icon).)*Nom de la famille/)
    expect(family).toMatch(field('lait'))
    const product = panel({ kind: 'product', id: 'p' })
    expect(product).toMatch(field('lait 1l'))
    expect(product).toContain(t.plan.productHint)
    expect(family).not.toContain(t.plan.productHint)
    // Nothing to save until the name changes.
    expect(family).toMatch(/<button type="submit"[^>]*disabled=""[^>]*>Renommer</)
    expect(panel({ kind: 'aisle', id: 'a' })).toMatch(field('crémerie'))
    for (const html of [panel({ kind: 'family', id: 'm' }, false), panel({ kind: 'product', id: 'p' }, false), panel({ kind: 'crate', id: 'crate:EAUX' })]) {
      expect(html).not.toContain(t.plan.rename)
    }
  })
  it('shows the labels of a product, its own only, on a phone too', () => {
    const client = new QueryClient()
    const product = (id: string, labels: string[]) => ({ id, name: id, labels, sources: [], bought: [], perKilo: false, prices: [] })
    client.setQueryData(['insight', 'm'], { shelf: milk, trend: '', listed: '', products: [product('p', ['LAIT DEMI ECR 1L', 'LAIT 1/2 ECREME']), product('q', ['LAIT ENTIER'])] })
    for (const editable of [true, false]) {
      const html = panel({ kind: 'product', id: 'p' }, editable, client)
      expect(html).toMatch(/Libellés sur vos tickets.*>LAIT DEMI ECR 1L<.*>LAIT 1\/2 ECREME</)
      expect(html).not.toContain('LAIT ENTIER')
      expect(html).not.toContain('/administration/tickets')
    }
    for (const piece of [{ kind: 'family', id: 'm' }, { kind: 'aisle', id: 'a' }, { kind: 'crate', id: 'crate:EAUX' }] as const) {
      expect(panel(piece, true, client)).not.toContain('LAIT DEMI')
    }
  })
  it('does not wait for the labels, and tells when they fail', async () => {
    const waiting = panel({ kind: 'product', id: 'p' })
    expect(waiting).toContain(t.loading)
    expect(waiting).toContain(t.plan.toFamily)
    const client = new QueryClient({ defaultOptions: { queries: { retry: false, retryOnMount: false } } })
    await client.prefetchQuery({ queryKey: ['insight', 'm'], queryFn: () => Promise.reject(new Error('offline')) })
    const failed = panel({ kind: 'product', id: 'p' }, true, client)
    expect(failed).toContain(t.plan.labelsFailed)
    expect(failed).toContain(t.retry)
    expect(failed).toContain(t.plan.toFamily)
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

it('says where the product that has the name is', () => {
  expect(t.plan.productTaken('lait 1l', 'lait')).toBe('Le produit « lait 1l » existe déjà, dans la famille « lait ».')
  expect(t.plan.productTaken('lait 1l', '')).toBe('Le produit « lait 1l » existe déjà.')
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

it('has one size of text beside the map', () => {
  // The title of the screen aside, no text has a size of its own.
  expect(screen.match(/(?<![\w-])(lg:)?text-(xs|sm|base|lg|xl|\dxl)\b/g)).toEqual(['text-base', 'lg:text-sm', 'lg:text-sm', 'text-xl'])
})

it('leaves the drawing library out of the other screens', () => {
  const sources = import.meta.glob<string>('../**/*.{ts,tsx}', { query: '?raw', import: 'default', eager: true })
  const users = Object.entries(sources).filter(([path, text]) => !path.includes('.test.') && text.includes("from '@xyflow/react'")).map(([path]) => path)
  expect(users).toEqual(['../ui/StoreMap.tsx'])
  expect(app + screen).not.toMatch(/import .* from '.*StoreMap'/)
})
