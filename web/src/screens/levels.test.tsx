import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter, Route, Routes } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { FoundPlace, Insight, LabelUse, PantryShelf, ProductInsight, PlacedReceipt } from '../api/client'
import { Guide } from './Guide'
import { ItemPage } from './ItemPage'
import { Pantry } from './Pantry'
import { FoundPurchases } from './ReceiptSearch'
import { Receipts } from './Receipts'
import { SortLabels } from './SortLabels'
import { Spending } from './Spending'

function shown(screen: ReactElement, cache: [unknown[], unknown][] = []) {
  const client = new QueryClient()
  for (const [key, data] of cache) client.setQueryData(key, data)
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/x']}><Routes><Route path=":id" element={screen} /></Routes></MemoryRouter>
    </QueryClientProvider>,
  )
}
/** Every icon, with the text after it: "family: Nom de la famille". */
const marked = (html: string) => html.split('<svg data-icon="').slice(1).map((part) => {
  const text = /<\/svg><\/span>(?:<span class="sr-only">[^<]*<\/span>)?<span[^>]*>([^<]*)/.exec(part)?.[1] ?? '?'
  return `${part.slice(0, part.indexOf('"'))}: ${text.trim()}`
})

const jar = (name: string, aisle: string): PantryShelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status: 'ok', unitDays: 7, daysLeft: 9, level: 1, lastPurchase: '2026-12-01',
  purchases: 3, onList: false, review: false, products: [], department: '', aisleId: aisle, aisle, placed: aisle !== '',
})
const label = (name: string): LabelUse => ({ label: name, count: 1, department: '', last: '2026-12-01', retailers: ['u'], product: 'riz 1kg', family: 'riz', toCheck: [], familyToCheck: false, similar: [] })
const sorting = (labels: string[]) => marked(shown(<SortLabels />, [[['labels'], labels.map(label)], [['items'], []], [['products'], []], [['ignored'], ['SAC']]]))

describe('the levels', () => {
  it('Placard: marks the aisles, not what has none', () => {
    const html = shown(<Pantry />, [[['pantry'], [jar('lait', 'frais'), jar('sel', '')]], [['labels'], []], [['imports'], { failed: [] }]])
    expect(html).toContain('Sans rayon')
    expect(marked(html)).toEqual(['aisle: Frais'])
  })
  it('Famille: marks its line, its fields and its titles', () => {
    const bought = (id: string): ProductInsight => ({ id, name: id, labels: [id], sources: [], perKilo: false, bought: [{ on: '2025-01-01', quantity: 1 }], prices: [] })
    const insight: Insight = { shelf: jar('lait', 'frais'), trend: '', products: [bought('a'), bought('b')], listed: '' }
    expect(marked(shown(<ItemPage />, [[['insight', 'x'], insight], [['pantry'], [{ ...insight.shelf, item: { ...insight.shelf.item, id: 'x' } }]]]))).toEqual([
      'family: Famille du rayon Frais', 'product: Produit à recommander', 'family: Nom de la famille', 'product: Produits de cette famille',
      'label: Libellés sur vos tickets :', 'label: Libellés sur vos tickets :', 'product: Achats et prix du produit',
    ])
  })
  it('Ranger: marks the label, its product and its family', () => {
    const row = ['product: Produit', 'family: Famille']
    expect(sorting(['RIZ', 'RIZ LG'])).toEqual(['label: RIZ', ...row, 'label: RIZ LG', ...row, 'label: Libellés ignorés'])
    expect(sorting(['RIZ'])).toEqual(['label: RIZ', ...row, 'label: Libellés ignorés'])
  })
  it('Ranger: tells the word to check on its row, ticked like the others', () => {
    const html = shown(<SortLabels />, [[['labels'], [label('RIZ'), { ...label('RIZ LG.'), toCheck: ['lg'] }]], [['items'], []], [['products'], []], [['ignored'], []]])
    expect(html.match(/À vérifier, peut-être abrégé : lg/g)).toHaveLength(1)
    expect(html.indexOf('RIZ LG.')).toBeLessThan(html.indexOf('>RIZ<'))
    expect(html.match(/checked=""/g)).toHaveLength(2)
  })
  it('Ranger: tells the family to check on its row', () => {
    const html = shown(<SortLabels />, [[['labels'], [label('RIZ'), { ...label('MIEL'), familyToCheck: true }]], [['items'], []], [['products'], []], [['ignored'], []]])
    expect(html.match(/Famille à vérifier/g)).toHaveLength(1)
    expect(html.indexOf('MIEL')).toBeLessThan(html.indexOf('>RIZ<'))
  })
  it('Habitudes: marks the aisles and what they unfold', () => {
    const place = (name: string) => ({ name, cents: 100, families: [{ itemId: 'i', name: 'lait', cents: 50 }], unsortedCents: 30, ignoredCents: 20 })
    const inside = ['family: lait', 'label: Libellés à ranger', 'label: Libellés ignorés']
    expect(marked(shown(<Spending cents={200} places={[place('frais'), place('')]} />))).toEqual(['aisle: Frais', ...inside, ...inside])
  })
  it('Tickets: marks the choice of an aisle, then the places of a search', () => {
    const receipt: PlacedReceipt = { number: 'r', purchasedAt: '2026-12-01T10:00:00Z', store: '', retailer: 'u', banner: '', channel: 'forwarded', totalCents: 100, lineCount: 0, pieces: 0, invalidated: false, problem: '', places: [] }
    expect(marked(shown(<Receipts />, [[['receipts'], [receipt]], [['imports'], { failed: [] }], [['me'], { email: '', name: '', canScan: true, scanMaxDays: 0, acceptWithoutDmarc: false }], [['scans'], []]]))).toEqual(['aisle: Repérer un rayon'])
    const place = (kind: FoundPlace['place'], item = ''): FoundPlace => ({ place: kind, itemId: item, item, count: 1, cents: 1, labels: [] })
    expect(marked(shown(<FoundPurchases words="lait" />, [[['receipts', 'search', 'lait'], [place('jar', 'lait'), place('unsorted'), place('ignored')]]])))
      .toEqual(['family: lait', 'label: À ranger', 'label: Ignorés'])
  })
  it('Guide: marks the four levels, drawn then defined, and those of the map', () => {
    const html = shown(<Guide />)
    const part = (from: string, to: string) => marked(html.slice(html.indexOf(`<section id="${from}"`), html.indexOf(`<section id="${to}"`)))
    const product = ['product: Produit', 'label: Libellé']
    expect(part('donnees', 'ranger')).toEqual(['aisle: Rayon', 'family: Famille', ...product, ...product, 'aisle: Rayon', 'family: Famille', ...product])
    const map = part('plan', 'administration')
    for (const text of ['aisle: Un rayon', 'family: Une famille', 'aisle: Crémerie', 'family: beurre']) expect(map).toContain(text)
    // A crate is not an aisle yet.
    expect(map).not.toContain('aisle: Surgelés')
  })
})
