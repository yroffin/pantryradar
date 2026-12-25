import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter, Route, Routes } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { ReceiptDetail } from '../api/client'
import { ReceiptPage, RereadAll } from './Receipts'

function shown(canScan: boolean, status: 'running' | 'done') {
  const client = new QueryClient()
  client.setQueryData(['me'], { email: '', name: '', canScan, scanMaxDays: 0, acceptWithoutDmarc: false })
  client.setQueryData(['scans'], [{ id: 's', status }])
  return renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter><RereadAll /></MemoryRouter></QueryClientProvider>)
}

describe('reading every receipt again', () => {
  it('asks first', () => {
    const html = shown(true, 'done')
    expect(html).toContain('Relire tous les tickets')
    expect(html).not.toContain('disabled=""')
    expect(html).not.toContain('Tout relire')
  })
  it('waits for the collection in progress', () => {
    expect(shown(true, 'running')).toContain('disabled=""')
  })
  it('needs a mailbox', () => {
    expect(shown(false, 'done')).not.toContain('<button')
  })
  it('tells why a valid receipt could not be read again', () => {
    const receipt: ReceiptDetail = {
      number: 'r-1', purchasedAt: '2026-12-01T10:00:00Z', store: '0002', retailer: 'carrefour', banner: 'market', channel: 'forwarded', totalCents: 1,
      lineCount: 0, pieces: 0, invalidated: false, problem: 'unknown line', departments: [], lines: [], text: '', hasPdf: false, readerVersion: 4, readAt: '', mails: [],
    }
    const client = new QueryClient()
    client.setQueryData(['receipts', 'r-1'], receipt)
    const html = renderToStaticMarkup(
      <QueryClientProvider client={client}>
        <MemoryRouter initialEntries={['/r-1']}><Routes><Route path=":number" element={<ReceiptPage />} /></Routes></MemoryRouter>
      </QueryClientProvider>,
    )
    expect(html).toContain('unknown line')
    expect(html).toContain('compte toujours')
    expect(html).toContain('Carrefour Market, magasin 0002')
  })
})
