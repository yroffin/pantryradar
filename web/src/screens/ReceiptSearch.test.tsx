import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { FoundPlace, FoundPurchase } from '../api/client'
import { FoundPurchases, searchable, summary } from './ReceiptSearch'

const purchase = (number: string, invalidated = false): FoundPurchase => ({
  number, retailer: 'carrefour', banner: 'market', purchasedAt: '2026-12-01T10:00:00Z', invalidated, department: 'D', label: 'L', cents: 300, quantity: 1, weightGrams: 0, unitPriceCents: 300,
})
const places: FoundPlace[] = [
  { place: 'jar', itemId: 'i1', item: 'hygiène', count: 1, cents: 300, labels: [
    { label: 'PAP.TOIL. X12', product: 'papier toilette x12', count: 1, cents: 300, purchases: [purchase('r-2', true), purchase('r-1')] }] },
  { place: 'unsorted', itemId: '', item: '', count: 1, cents: 300, labels: [
    { label: 'PAPIER A4', product: '', count: 1, cents: 300, purchases: [purchase('r-1')] }] },
]

function shown(found: FoundPlace[]) {
  const client = new QueryClient()
  client.setQueryData(['receipts', 'search', 'papier'], found)
  return renderToStaticMarkup(
    <QueryClientProvider client={client}><MemoryRouter><FoundPurchases words="papier" /></MemoryRouter></QueryClientProvider>,
  )
}

describe('search of purchases', () => {
  it('needs two letters or digits', () => {
    expect(['', 'a', 'a ', '%_', 'œu', 'x6'].map(searchable)).toEqual([false, false, false, false, true, true])
  })
  it('adds up the places and counts the jars', () => {
    expect(summary(places)).toEqual({ count: 2, cents: 600, jars: 1 })
  })
  it('links to the jar, the receipts and the sorting', () => {
    const html = shown(places)
    for (const link of ['/habitudes/i1', '/administration/tickets/r-1', '/ranger?libelle=PAPIER%20A4']) expect(html).toContain(`href="${link}"`)
    expect(html).toContain('invalidé')
    expect(html).toContain('Carrefour Market, 1 ×')
    expect(html).toContain('dans 1 bocal')
  })
  it('says when nothing is found', () => {
    expect(shown([])).toContain('Aucun achat pour « papier ».')
  })
})
