import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { PlacedReceipt } from '../api/client'
import { t } from '../i18n'
import { Rail } from '../ui/Rail'
import { RailSketch } from '../ui/ReceiptsSketch'
import { ShopMark } from '../ui/Shop'
import { Receipts } from './Receipts'

const receipt = (number: string, more: Partial<PlacedReceipt> = {}): PlacedReceipt => ({
  number, purchasedAt: '2026-12-01T10:00:00Z', store: '', retailer: 'u', banner: '', channel: 'shop_mail', totalCents: 300, lineCount: 2, pieces: 2,
  invalidated: false, problem: '', places: [{ name: 'OEUFS', cents: 100 }, { name: 'DIVERS', cents: 200 }], ...more,
})
const superU = receipt('u-1')
const market = receipt('c-1', { retailer: 'carrefour', banner: 'market', channel: 'forwarded', places: [{ name: '', cents: 300 }] })
const fourgon = receipt('f-1', { retailer: 'fourgon', channel: 'upload', places: [{ name: '', cents: 300 }] })

const rail = (receipts: PlacedReceipt[], place = '') => renderToStaticMarkup(<MemoryRouter><Rail receipts={receipts} place={place} /></MemoryRouter>)
const strips = (html: string) => [...html.matchAll(/<a .*?<\/a>/g)].map(([strip]) => strip)
const key = (html: string) => {
  const [list = ''] = new RegExp(`<ul aria-label="${t.receipts.key}".*?</ul>`).exec(html) ?? []
  return [...list.matchAll(/<li.*?<\/li>/g)].map(([li]) => li.replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ').trim())
}
function page(receipts: PlacedReceipt[], address = '/') {
  const client = new QueryClient()
  client.setQueryData(['receipts'], receipts)
  client.setQueryData(['imports'], { failed: [] })
  return renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter initialEntries={[address]}><Receipts /></MemoryRouter></QueryClientProvider>)
}
const rows = (html: string) => strips(html.slice(html.indexOf(t.receipts.all)))

describe('the origin of the receipts', () => {
  it('is the clip and the colour of each strip, whose length stays the total', () => {
    const [f = '', c = '', u = ''] = strips(rail([superU, market, fourgon]))
    expect(u).toMatch(/bg-jar-2">U</)
    expect(c).toMatch(/bg-jar-4">CM</)
    expect(f).toMatch(/bg-jar-5">F</)
    // The clip, then a slice per place.
    expect(u.match(/bg-jar-2/g)).toHaveLength(3)
    expect(c.match(/bg-jar-4/g)).toHaveLength(2)
    expect(f.match(/bg-jar-5/g)).toHaveLength(2)
    for (const strip of [u, c, f]) expect(strip).toContain('height:240px')
  })
  it('chooses nothing for what has no place', () => {
    const html = page([superU, market])
    expect(html).not.toContain('bg-highlight')
    expect(html).not.toContain('Sans rayon')
  })
  it('leaves the colour to the aisle chosen, but on the clips', () => {
    const [c = '', u = ''] = strips(rail([superU, market], 'OEUFS'))
    expect(u.match(/bg-jar-2/g)).toHaveLength(1)
    expect(u.match(/bg-highlight/g)).toHaveLength(1)
    expect(u.match(/bg-muted/g)).toHaveLength(1)
    expect(c.match(/bg-jar-4/g)).toHaveLength(1)
    expect(c).not.toContain('bg-highlight')
  })
  it('lights up what every shop has in the aisle chosen', () => {
    const drinks = (r: PlacedReceipt): PlacedReceipt => ({ ...r, places: [{ name: 'Boissons sans alcool', cents: 100 }, { name: '', cents: 200 }] })
    for (const strip of strips(rail([drinks(superU), drinks(market), drinks(fourgon)], 'Boissons sans alcool'))) {
      expect(strip.match(/bg-highlight/g)).toHaveLength(1)
      expect(strip.match(/bg-muted/g)).toHaveLength(1)
    }
  })
  it('offers the aisles of the receipts shown, by name, once', () => {
    const at = (r: PlacedReceipt, ...names: string[]) => ({ ...r, places: names.map((name) => ({ name, cents: 100 })) })
    const html = page([at(superU, 'épicerie', 'boissons'), at(fourgon, '', 'boissons')])
    expect([...html.matchAll(/<option[^>]*>([^<]*)</g)].map((m) => m[1])).toEqual(['Aucun', 'Boissons', 'Épicerie'])
  })
  it('keeps the clip of an invalidated receipt, hatched and crossed out', () => {
    const [u = ''] = strips(rail([{ ...superU, invalidated: true }]))
    expect(u).toMatch(/bg-jar-2">U</)
    expect(u.match(/bg-jar-2/g)).toHaveLength(1)
    expect(u).toContain('hatched')
    expect(u).toContain('var(--color-alert)')
  })
  it('is told above the rail, with the date and the total', () => {
    const html = rail([market, superU])
    const above = html.slice(0, html.indexOf('role="group"'))
    for (const text of ['>CM<', 'Carrefour Market', t.receipts.at(market), 'Mail transféré', '3,00']) expect(above).toContain(text)
  })
  it('has a key with what is there only', () => {
    expect(key(rail([superU, market, superU]))).toEqual(['U Super U', 'CM Carrefour Market', 'Mail automatique', 'Mail transféré'])
    expect(key(rail([fourgon]))).toEqual(['F Le Fourgon', 'Fichier déposé'])
  })
  it('starts each row of the list', () => {
    const [u = '', c = ''] = rows(page([superU, market]))
    expect(u).toMatch(/bg-jar-2">U<.*<svg.*Mail automatique.*Super U/)
    expect(c).toMatch(/bg-jar-4">CM<.*<svg.*Mail transféré.*Carrefour Market/)
  })
  it('is said once by a screen reader, without the letters', () => {
    const html = page([market])
    expect(strips(rail([market]))[0]).toContain(`aria-label="Carrefour Market, Mail transféré, `)
    const [row = ''] = rows(html)
    expect(row.match(/Carrefour Market/g)).toHaveLength(1)
    expect(row.match(/Mail transféré/g)).toHaveLength(1)
    expect(row).toMatch(/class="sr-only">Mail transféré</)
    for (const [tag] of html.matchAll(/<span[^>]*>CM</g)) expect(tag).toContain('aria-hidden="true"')
  })
  it('follows the same rules for one shop', () => {
    const html = page([superU, market], '/?enseigne=carrefour-market')
    expect(key(html)).toEqual(['CM Carrefour Market', 'Mail transféré'])
    expect(rows(html)[0]).toContain('>CM<')
    expect(html).not.toContain('bg-jar-2')
  })
  it('is a question mark when the shop is not known', () => {
    expect(renderToStaticMarkup(<ShopMark from={{ retailer: '', banner: '' }} />)).toMatch(/bg-muted.*>\?</)
    const html = rail([receipt('x', { retailer: '', channel: '' })])
    expect(html).toContain('Provenance inconnue')
    expect(key(html)).toEqual(['? Enseigne inconnue'])
  })
  it('is drawn and told in the guide', () => {
    const html = renderToStaticMarkup(<RailSketch />)
    for (const mark of ['>U<', '>CM<', '>F<', 'bg-jar-2', 'bg-jar-4', 'bg-jar-5']) expect(html).toContain(mark)
    expect(t.guide.admin.railText).toMatch(/pince.*enseigne.*couleur/)
  })
})
