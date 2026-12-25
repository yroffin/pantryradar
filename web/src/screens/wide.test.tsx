import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterAll, beforeAll, describe, expect, it, vi } from 'vitest'
import type { Insight, LabelUse, Overview, PantryShelf, ProductInsight, PlacedReceipt, ReceiptDetail, Scan } from '../api/client'
import { Administration, ScanPage } from './Administration'
import { Guide } from './Guide'
import { Habits } from './Habits'
import { ItemPage } from './ItemPage'
import { List } from './List'
import { Pantry } from './Pantry'
import { ReceiptPage, Receipts } from './Receipts'
import { Review } from './Review'
import { SortLabels } from './SortLabels'

const jar = (name: string, aisle: string): PantryShelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status: 'low', unitDays: 7, daysLeft: 0, level: 0, lastPurchase: '2026-12-01',
  purchases: 3, onList: false, review: true, products: [], department: '', aisleId: aisle, aisle, placed: true,
})
const eggs = jar('œufs', 'Frais')
const bought: ProductInsight = {
  id: 'x12', name: 'œufs x12', labels: ['OEUFS X12'], sources: [], perKilo: false, bought: [{ on: '2025-01-01', quantity: 1 }], prices: [],
}
const insight: Insight = { shelf: eggs, trend: '', products: [bought], listed: '' }
const overview: Overview = {
  receipts: 1, since: '2026-12-01', averageBasketCents: 100, tripsPerMonth: 1, months: [{ name: '2026-12', cents: 100 }],
  spending: { cents: 100, places: [{ name: 'Frais', cents: 100, families: [], unsortedCents: 0, ignoredCents: 0 }] },
}
const receipt: PlacedReceipt = {
  number: 'r-1', purchasedAt: '2026-12-01T10:00:00Z', store: '0002', retailer: 'u', banner: '', channel: 'forwarded', totalCents: 100,
  lineCount: 0, pieces: 0, invalidated: false, problem: '', places: [],
}
const detail: ReceiptDetail = { ...receipt, lines: [], text: 'as extracted', hasPdf: true, readerVersion: 1, readAt: '', mails: [] }
const scan = { id: 's-1', status: 'done', origin: 'manual', startedAt: '2026-12-01T10:00:00Z', ms: 1, steps: [], shops: [] } as unknown as Scan
const label = (name: string): LabelUse => ({
  label: name, count: 1, department: '', last: '2026-12-01', retailers: ['u'], product: name, family: name, toCheck: [], familyToCheck: false, similar: [],
})
const entries = [{ item: eggs.item, product: '', done: false }]

const cache: [unknown[], unknown][] = [
  [['pantry'], [eggs, jar('riz', 'Epicerie')]], [['labels'], []], [['imports'], { failed: [] }], [['overview'], overview], [['insight', 'x'], insight],
  [['list'], entries], [['items'], []], [['products'], []], [['receipts'], [receipt]], [['receipts', 'x'], detail], [['ignored'], []],
  [['me'], { email: '', name: '', canScan: true, forwardTo: '', scanMaxDays: 0, acceptWithoutDmarc: false }], [['scans'], [scan]], [['scans', 'x'], scan],
]

function shown(screen: ReactElement, more: [unknown[], unknown][] = []) {
  const client = new QueryClient()
  for (const [key, data] of [...cache, ...more]) client.setQueryData(key, data)
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/x']}><Routes><Route path=":id" element={screen} /></Routes></MemoryRouter>
    </QueryClientProvider>,
  )
}
/** The receipt has another name for its parameter. */
const ticket = () => {
  const client = new QueryClient()
  client.setQueryData(['receipts', 'x'], detail)
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/x']}><Routes><Route path=":number" element={<ReceiptPage />} /></Routes></MemoryRouter>
    </QueryClientProvider>,
  )
}
const main = (html: string) => /<main class="([^"]*)"/.exec(html)?.[1]?.split(' ') ?? []
const inOrder = (html: string, texts: string[]) => {
  const at = texts.map((text) => html.indexOf(text))
  expect(at).not.toContain(-1)
  expect(at).toEqual([...at].sort((a, b) => a - b))
}
const batch: [unknown[], unknown][] = [[['labels'], [label('riz'), label('lait')]]]

const wide: [string, () => string][] = [
  ['Placard', () => shown(<Pantry />)], ['Habitudes', () => shown(<Habits />)], ['Famille', () => shown(<ItemPage />)], ['Liste', () => shown(<List />)],
  ['Ranger, by batch', () => shown(<SortLabels />, batch)], ['Administration', () => shown(<Administration />)], ['Tickets', () => shown(<Receipts />)],
  ['Ticket', ticket], ['Guide', () => shown(<Guide />)],
]
const narrow: [string, () => string][] = [
  ['Avant de commander', () => shown(<Review />)], ['Collecte', () => shown(<ScanPage />)],
  ['Ranger, one label at a time', () => shown(<SortLabels />, [[['labels'], [label('riz')]]])],
]

describe('the width of a computer', () => {
  beforeAll(() => { vi.stubGlobal('navigator', { clipboard: {} }) })
  afterAll(() => { vi.unstubAllGlobals() })

  it.each(wide)('is shared out by %s, which stays one column on a phone', (_, render) => {
    const html = render()
    expect(main(html)).toEqual(expect.arrayContaining(['max-w-lg', 'lg:max-w-480']))
    expect(html).toContain('lg:grid')
    // What shares it out does not exist under 1024 px.
    for (const [, names = ''] of html.matchAll(/class="([^"]*\blg:(?:grid|flex)\b[^"]*)"/g)) {
      expect(names.split(' ')).not.toContain('grid')
    }
  })
  it.each(narrow)('is left alone by %s', (_, render) => {
    const classes = main(render())
    expect(classes).toContain('max-w-lg')
    expect(classes).not.toContain('lg:max-w-480')
  })
  it('puts aisles side by side, three smaller jars to a shelf', () => {
    const html = shown(<Pantry />)
    expect(html).toMatch(/minmax\(16rem,1fr\).*Epicerie.*Frais/)
    expect(html).toContain('grid-cols-3')
    // Drawn as on a phone, reduced from 1024 px, with the board of the free places.
    expect(html).toContain('<svg width="80"')
    expect(html).toContain('lg:[&amp;_svg]:w-14')
    expect(html).toContain('lg:h-[77.2px]')
  })
  it('keeps the order of a phone, that the keyboard follows', () => {
    inOrder(shown(<List />), ['type="submit"', 'type="checkbox"', 'Cochez au fur', 'Copier'])
    inOrder(shown(<ItemPage />), ['Il n’y en a plus', 'Quand proposer', 'Produits de cette famille', 'Achats et prix'])
    inOrder(shown(<Receipts />), ['Chercher un achat', 'Repérer un rayon', 'Du plus récent'])
    inOrder(ticket(), ['Total', 'as extracted', 'Invalider'])
  })
})
