import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { t } from '../i18n'
import { Guide } from './Guide'

// Without a query client: the page would fail if it asked anything to the server.
const html = renderToStaticMarkup(<MemoryRouter><Guide /></MemoryRouter>)

describe('the guide', () => {
  it('draws the hierarchy, from the aisle down to a line of the receipt', () => {
    const figure = /<figure.*?<\/figure>/.exec(html)?.[0] ?? ''
    expect(figure).toMatch(/>Rayon<.*>Famille<.*>Produit<.*>Libellé<.*>Ticket</)
    const { products, lines } = t.guide.example
    for (const p of products) expect(lines.map((l) => l.label)).toContain(p.label)
    expect(figure.match(/bg-highlight/g)).toHaveLength(products.length)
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
    for (const text of [...Object.values(t.scans.steps), ...Object.values(t.guide.admin.steps), ...Object.values(t.guide.admin.invalidate)]) expect(part).toContain(text)
    expect(part).toContain('hatched')
  })
  it('leads to a part, then to its screen', () => {
    const links = [...html.matchAll(/href="([^"]*)"/g)].map((m) => m[1])
    expect(links).toEqual(['#donnees', '#ranger', '#racheter', '#liste', '#habitudes', '#plan', '#administration', '/ranger', '/revue', '/liste', '/habitudes', '/plan', '/administration'])
  })
})
