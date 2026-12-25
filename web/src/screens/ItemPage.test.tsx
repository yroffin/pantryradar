import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Insight, ProductInsight } from '../api/client'
import { ItemPage } from './ItemPage'

const x12: ProductInsight = {
  id: 'x12', name: 'œufs x12', labels: ['OEUFS X12'], sources: [
    { label: 'OEUFS X12', retailer: 'carrefour', count: 1, number: 'carrefour-1', at: '2026-12-01T18:00:00+01:00' },
    { label: 'OEUFS X12', retailer: 'u', count: 2, number: 'u-1', at: '2026-11-01T18:00:00+01:00' },
  ], perKilo: false,
  bought: [{ on: '2026-11-01', quantity: 1 }, { on: '2026-12-01', quantity: 2 }], prices: [{ on: '2026-11-01', cents: 380 }, { on: '2026-12-01', cents: 380 }],
}
const x6: ProductInsight = {
  id: 'x6', name: 'œufs x6', labels: ['OEUFS X6'], sources: [], perKilo: false,
  bought: [{ on: '2025-03-02', quantity: 5 }], prices: [{ on: '2025-03-02', cents: 215 }],
}

function page(products: ProductInsight[], listed = '', place?: { aisle: string; department: string }) {
  const insight: Insight = {
    shelf: { item: { id: 'eggs', name: 'œufs', kind: 'cyclic', manualDays: 0 }, status: 'ok', unitDays: 12, daysLeft: 9, level: 0.8, lastPurchase: '2026-12-01', purchases: 3, onList: false, review: false },
    trend: '', products, listed,
  }
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } })
  client.setQueryData(['insight', 'eggs'], insight)
  if (place) client.setQueryData(['pantry'], [{ ...insight.shelf, ...place }])
  return renderToStaticMarkup(
    <QueryClientProvider client={client}>
      <MemoryRouter initialEntries={['/habitudes/eggs']}>
        <Routes><Route path="habitudes/:id" element={<ItemPage />} /></Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  ).replace(/\s/g, ' ')
}

const checked = (html: string, name: string) =>
  [...html.matchAll(/<input[^>]*>(?=<span[^>]*>([^<]*))/g)].filter(([tag]) => tag.includes(`name="${name}"`) && tag.includes('checked')).map((m) => m[1])

describe('Produit', () => {
  beforeEach(() => {
    vi.useFakeTimers({ now: new Date('2026-12-24T12:00:00Z') })
  })
  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows the purchases and the price of the usual product, whatever the list asks for', () => {
    const html = page([x12, x6], 'x6')
    expect(checked(html, 'shown')).toEqual(['œufs x12'])
    expect(checked(html, 'order')).toEqual(['œufs x6'])
    expect(html).toContain('2 jours d’achat, 3 achetés')
    expect(html).toContain('stable depuis le 1 novembre 2026')
    expect(html).not.toContain('acheté une seule fois')
  })
  it('says that it is a family, and where it stands', () => {
    expect(page([x12], '', { aisle: 'crémerie', department: 'OEUFS' })).toContain('Famille du rayon Crémerie')
    expect(page([x12], '', { aisle: '', department: 'OEUFS' })).toContain('Famille du rayon Oeufs')
    expect(page([x12], '', { aisle: '', department: '' })).toContain('Famille sans rayon')
    expect(page([x12])).toContain('>Famille</span>')
  })
  it('goes from the family to its products, their labels, then what was bought of one', () => {
    const html = page([x12, x6])
    const at = ['Famille', 'Il en faut tous les 12 jours', 'Quand proposer cette famille', 'Nom de la famille', 'Produits de cette famille', 'Libellés sur vos tickets', 'Achats et prix du produit'].map((words) => html.indexOf(words))
    expect(at).not.toContain(-1)
    expect(at).toEqual([...at].sort((a, b) => a - b))
  })
  it('puts one choice above both sections', () => {
    const html = page([x12, x6])
    expect(html.split('Achats et prix du produit')).toHaveLength(2)
    expect(html.indexOf('Achats et prix du produit')).toBeLessThan(html.indexOf('Achats des douze derniers mois'))
  })
  it('leads from each label to the last receipt of each shop', () => {
    const html = page([x12])
    expect(html).toContain('href="/administration/tickets/carrefour-1"')
    expect(html).toContain('Carrefour, 1 achat, dernier ticket le 1 décembre 2026')
    expect(html).toContain('href="/administration/tickets/u-1"')
    expect(html).toContain('Magasins U, 2 achats, dernier ticket le 1 novembre 2026')
  })
  it('names the only product, without a choice', () => {
    const html = page([x12])
    expect(checked(html, 'shown')).toEqual([])
    expect(html).toContain('Achats et prix du produit')
    expect(html).toContain('>œufs x12</p>')
  })
  it('gives the last purchase and the price of a product not bought for a year', () => {
    const html = page([x6])
    expect(html).toContain('Aucun achat depuis un an. Le dernier date du 2 mars 2025.')
    expect(html).toContain('acheté une seule fois, le 2 mars 2025')
  })
})
