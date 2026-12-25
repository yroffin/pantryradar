import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { expect, it } from 'vitest'
import type { Overview, PantryShelf } from '../api/client'
import { Habits } from './Habits'

it('lists the families with their rhythm, and leaves the sign-out to the bar', () => {
  const overview: Overview = { receipts: 1, since: '2026-12-01', averageBasketCents: 100, tripsPerMonth: 1, months: [], spending: { cents: 0, places: [] } }
  const jar = (name: string, unitDays: number): PantryShelf => ({
    item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status: 'ok', unitDays, daysLeft: 0, level: 0, lastPurchase: '',
    purchases: 0, onList: false, review: false, products: [], department: '', aisleId: '', aisle: '', placed: false,
  })
  const client = new QueryClient()
  client.setQueryData(['overview'], overview)
  client.setQueryData(['pantry'], [jar('lait', 5), jar('beurre', 21), jar('sel', 0)])
  const html = renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter><Habits /></MemoryRouter></QueryClientProvider>)
  expect(html).toMatch(/Vos familles de produits.*beurre.*toutes les 3 semaines.*lait.*tous les 5 jours.*sel/)
  expect(html).not.toContain('Se déconnecter')
})
