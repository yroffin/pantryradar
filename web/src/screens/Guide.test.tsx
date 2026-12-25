import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { t } from '../i18n'
import { FullJar } from '../ui/Jar'
import { Pack } from '../ui/Pack'
import { Guide } from './Guide'

/** How many times a drawing is there, told by its outline. */
const outlineOf = (drawing: ReactNode) => / d="[^"]*"/.exec(renderToStaticMarkup(drawing))?.[0] ?? '?'
const count = (part: string, drawing: ReactNode) => part.split(outlineOf(drawing)).length - 1
const jar = <FullJar colour="" size={1} />
const pack = <Pack colour="" size={1} />

// Without a query client: the page would fail if it asked anything to the server.
const html = renderToStaticMarkup(<MemoryRouter><Guide /></MemoryRouter>)

describe('the guide', () => {
  it('draws the hierarchy, from the aisle down to a line of the receipt', () => {
    const figure = /<figure.*?<\/figure>/.exec(html)?.[0] ?? ''
    expect(figure).toMatch(/>Rayon<.*>Famille<.*>Produit<.*>Libellé<.*>Ticket</)
    const { products, lines } = t.guide.example
    for (const p of products) expect(lines.map((l) => l.label)).toContain(p.label)
    expect(figure.match(/bg-highlight/g)).toHaveLength(products.length)
    // One jar for the family, a box for each of its products.
    expect([count(figure, jar), count(figure, pack)]).toEqual([1, products.length])
  })
  it('explains sorting, what to buy again, the list, the habits, the map and the receipts, in this order', () => {
    const at = [t.guide.data, t.guide.sort, t.guide.need, t.guide.list, t.guide.habits, t.guide.plan, t.guide.admin].map((part) => html.indexOf(`<section id="${part.id}"`))
    expect(at).not.toContain(-1)
    expect(at).toEqual([...at].sort((a, b) => a - b))
  })
  it('draws the map: its parts, the distances, and every move with what receives it', () => {
    const plan = html.slice(html.indexOf('<section id="plan"'), html.indexOf('<section id="administration"'))
    const { parts, zoom, moves } = t.guide.plan
    for (const text of [...parts.map((p) => p.name), ...zoom, ...Object.values(moves).map((m) => m.name)]) expect(plan).toContain(text)
    expect(plan.match(/outline-highlight/g)).toHaveLength(Object.keys(moves).length)
    expect(count(plan, jar)).toBe(0)
    expect(count(plan, pack)).toBeGreaterThan(0)
    expect(plan).not.toMatch(/boca(l|ux)/)
    expect(plan).toContain('Les libellés d’un produit')
    expect(plan).toContain('renommer un produit')
  })
  it('draws Habitudes: the months, the aisles with one unfolded, the rhythm and the page of a family', () => {
    const part = html.slice(html.indexOf('<section id="habitudes"'), html.indexOf('<section id="plan"'))
    const { example, parts } = t.guide.habits
    for (const p of example.places) for (const name of [p.name, ...p.families.map((f) => f.name)]) expect(part).toContain(`>${name}<`)
    expect(part.split(`>${example.rhythm.bought}<`)).toHaveLength(4)
    for (const p of parts) expect(part).toContain(p.name)
  })
  it('draws Administration: every step of a collection, the strips and a receipt read again', () => {
    const part = html.slice(html.indexOf('<section id="administration"'))
    for (const text of [...Object.values(t.guide.admin.ways), ...Object.values(t.uploads.ways)]) expect(part).toContain(text)
    for (const text of [...Object.values(t.scans.steps), ...Object.values(t.guide.admin.steps), ...Object.values(t.guide.admin.invalidate)]) expect(part).toContain(text)
    expect(part).toContain('hatched')
    expect(part).toContain(t.guide.admin.resetText)
  })
  it('tells the upload in two steps, between the collection and the strips', () => {
    const { uploadTitle, uploadTexts, upload, collectTitle, railTitle } = t.guide.admin
    const at = [collectTitle, uploadTitle, ...uploadTexts, railTitle].map((text) => html.lastIndexOf(text))
    expect(at).not.toContain(-1)
    expect(at).toEqual([...at].sort((a, b) => a - b))
    for (const { name, state } of upload.files) expect(html).toMatch(new RegExp(`>${name}<.*>${t.uploads.states[state]}<`))
    expect(uploadTexts.join(' ')).toMatch(/Rien n’est chargé avant.*aucune trace.*On ne corrige rien.*TTC/)
  })
  it('names the ways in that are true: receipts and invoices, by mail or by file', () => {
    expect(t.guide.intro).toContain('factures')
    expect(t.guide.sort.steps[0]).toMatch(/mail.*fichiers/)
    expect(t.guide.admin.ways.upload).toMatch(/Le Fourgon.*Super U.*Carrefour/)
    expect(t.uploads.formats).toMatch(/Le Fourgon.*Super U.*Carrefour/)
  })
  it('leads to a part, then to its screen', () => {
    const links = [...html.matchAll(/href="([^"]*)"/g)].map((m) => m[1])
    expect(links).toEqual(['#donnees', '#ranger', '#racheter', '#liste', '#habitudes', '#plan', '#administration', '/ranger', '/revue', '/liste', '/habitudes', '/plan', '/administration'])
  })
})
