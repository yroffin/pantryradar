import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter, Route, Routes } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { MailTrace, PlacedReceipt } from '../api/client'
import { t } from '../i18n'
import { byShop } from '../ui/Shop'
import { Administration, ScanPage } from './Administration'
import { Receipts } from './Receipts'

const receipt = (number: string, more: Partial<PlacedReceipt>): PlacedReceipt => ({
  number, purchasedAt: '2026-10-12T10:00:00Z', store: '', retailer: 'u', banner: '', channel: 'shop_mail', totalCents: 100, lineCount: 1, pieces: 1,
  invalidated: false, problem: '', places: [], ...more,
})
const receipts = [
  receipt('u-1', {}), receipt('u-2', { channel: 'forwarded', purchasedAt: '2026-11-03T10:00:00Z' }),
  receipt('c-1', { retailer: 'carrefour', banner: 'market', channel: 'forwarded' }), receipt('f-1', { retailer: 'fourgon', channel: 'upload' }),
]
const unread = { id: 'm', retailer: 'carrefour', banner: 'express', error: 'no article', at: '2026-10-12T10:00:00Z', sentAt: '', subject: '', kept: [] } as unknown as MailTrace

function shown(canScan: boolean, acceptWithoutDmarc: boolean, scans: unknown[] = []) {
  const client = new QueryClient()
  client.setQueryData(['me'], { email: '', name: '', canScan, forwardTo: canScan ? 'home+tickets@example.com' : '', scanMaxDays: 0, acceptWithoutDmarc })
  client.setQueryData(['scans'], scans)
  client.setQueryData(['imports'], { last: '', failed: [unread] })
  client.setQueryData(['receipts'], receipts)
  const html = renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter><Administration /></MemoryRouter></QueryClientProvider>)
  return { html, box: /<input type="checkbox"[^>]*>/.exec(html)?.[0] ?? '' }
}

describe('the button that collects', () => {
  const button = (html: string) => new RegExp(`<button[^>]*>${t.scans.start}`).exec(html)?.[0] ?? ''
  it('looks like the main action, before its option', () => {
    const { html, box } = shown(true, false)
    expect(button(html)).toContain('bg-primary')
    expect(button(html)).not.toContain('disabled=""')
    expect(html.indexOf(button(html))).toBeLessThan(html.indexOf(box))
  })
  it('waits while a collection runs', () => {
    const running = { id: 's', status: 'running', origin: 'app', startedAt: '2026-12-25T10:00:00Z', ms: 0, steps: [], shops: [] }
    expect(button(shown(true, false, [running]).html)).toContain('disabled=""')
  })
})

describe('the box that accepts mails without DMARC', () => {
  it('is free and not ticked, for the next collection only', () => {
    const { html, box } = shown(true, false)
    expect(box).not.toBe('')
    expect(box).not.toMatch(/checked|disabled/)
    expect(html).toContain(t.scans.withoutDmarcText)
  })
  it('is ticked and locked when the server accepts them already', () => {
    const { html, box } = shown(true, true)
    expect(box).toContain('checked=""')
    expect(box).toContain('disabled=""')
    expect(html).toContain(t.scans.withoutDmarcSet)
  })
  it('is not there without mailbox', () => { expect(shown(false, false).box).toBe('') })
})

describe('the sources of data', () => {
  const upload = { id: 'up', status: 'done', origin: 'upload', startedAt: '2026-12-25T10:00:00Z', ms: 0, steps: [], shops: [{ retailer: 'fourgon', banner: '' }], imported: 2, unreadable: 0 }
  const collection = { ...upload, id: 'co', origin: 'app', shops: [], imported: 3 }
  const html = shown(true, false, [upload, collection]).html

  it('has two ways to bring purchases in, by mail and by file', () => {
    expect(html).toMatch(/>Alimenter<.*>Par mail<.*home\+tickets@example\.com.*>Par fichier<.*type="file".*Le Fourgon/)
    expect(shown(false, false).html).toMatch(new RegExp(`>Par mail<.*${t.scans.noMailbox}.*type="file"`))
  })
  it('has a card per shop, the three of Carrefour apart, that opens its receipts', () => {
    expect([...html.matchAll(/enseigne=([^"]*)"/g)].map((m) => m[1])).toEqual(['u', 'carrefour-market', 'carrefour-express', 'carrefour-contact', 'fourgon'])
  })
  it('counts by shop, with every way in, the last purchase and the unreadable mails', () => {
    const [u, market, express, , fourgon] = byShop(receipts, [unread])
    expect(u).toMatchObject({ count: 2, last: '2026-11-03T10:00:00Z', ways: ['shop_mail', 'forwarded'], unreadable: 0 })
    expect(market).toMatchObject({ count: 1, ways: ['forwarded'] })
    expect(express).toMatchObject({ count: 0, last: '', ways: ['forwarded'], unreadable: 1 })
    expect(fourgon).toMatchObject({ count: 1, ways: ['upload'] })
    expect(html).toContain('1 facture<')
  })
  it('puts collections and uploads in one history, the outcome of the mails staying with the mails', () => {
    const history = html.slice(html.indexOf(t.scans.history))
    expect(history).toMatch(/collectes\/up".*>Fichiers<.*2 achats chargés \(Le Fourgon\).*collectes\/co".*>Mails<.*3 tickets importés/)
    expect(/role="status".*?<\/p>/.exec(html)?.[0]).toContain('3 tickets importés')
  })
  it('keeps the rest below', () => {
    const at = [t.scans.history, t.receipts.link, t.scans.withoutDmarc, t.reset.title].map((text) => html.indexOf(`${text}<`))
    expect(at).not.toContain(-1)
    expect(at).toEqual([...at].sort((a, b) => a - b))
  })
  it('opens no mailbox to load files', () => {
    const steps = (['open', 'search', 'read', 'save', 'update'] as const).map((name) => ({ name, state: 'done', ms: 1 }))
    const page = (scan: object) => {
      const client = new QueryClient()
      client.setQueryData(['scans', 'x'], { ...scan, steps })
      return renderToStaticMarkup(
        <QueryClientProvider client={client}><MemoryRouter initialEntries={['/x']}><Routes><Route path=":id" element={<ScanPage />} /></Routes></MemoryRouter></QueryClientProvider>,
      )
    }
    expect(page(collection)).toContain(t.scans.steps.open)
    expect(page(upload)).not.toContain(t.scans.steps.open)
    expect(page(upload)).toContain(t.scans.steps.save)
  })
  it('leads to the receipts of one shop', () => {
    const client = new QueryClient()
    client.setQueryData(['receipts'], receipts)
    client.setQueryData(['imports'], { last: '', failed: [unread] })
    const of = (address: string) => renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter initialEntries={[address]}><Receipts /></MemoryRouter></QueryClientProvider>)
    const numbers = (page: string) => [...new Set([...page.matchAll(/tickets\/([a-z]-\d)"/g)].map((m) => m[1]))].sort()
    expect(numbers(of('/?enseigne=fourgon'))).toEqual(['f-1'])
    expect(of('/?enseigne=fourgon')).not.toContain('illisible')
    expect(of('/?enseigne=carrefour-express')).toContain('1 mail illisible')
    expect(numbers(of('/'))).toEqual(['c-1', 'f-1', 'u-1', 'u-2'])
  })
})
