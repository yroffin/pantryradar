import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import type { PlaceSpend } from '../api/client'
import { Spending } from './Spending'

const place = (name: string, cents: number, more: Partial<PlaceSpend> = {}): PlaceSpend => ({ name, cents, families: [], unsortedCents: 0, ignoredCents: 0, ...more })
const shown = (places: PlaceSpend[]) =>
  renderToStaticMarkup(<MemoryRouter><Spending cents={places.reduce((n, p) => n + p.cents, 0)} places={places} /></MemoryRouter>).replace(/\s/g, ' ')
const letters = (n: number) => [...'ABCDEFG'].slice(0, n).map((name, i) => place(name, 1000 - i * 100))

describe('where the money goes', () => {
  it('gives the total', () => {
    expect(shown([place('EPICERIE', 1200), place('', 800)])).toContain('20 € au total, par rayon puis par famille')
  })
  it('shows five places, without a line for the others', () => {
    const html = shown(letters(5))
    expect(html.match(/<details/g)).toHaveLength(5)
    expect(html).not.toContain('Autre')
  })
  it('puts the others in one line, with their number and their sum, and keeps them inside', () => {
    const html = shown(letters(7))
    expect(html).toMatch(/Autres rayons \(2\)(<\/span>)+<span[^>]*>9 €</)
    expect(html.match(/<details/g)).toHaveLength(8)
    expect(html.indexOf('>G<')).toBeGreaterThan(html.indexOf('Autres rayons'))
  })
  it('unfolds a place: its families, then what is to sort and what is ignored', () => {
    const html = shown([place('EPICERIE', 6000, { families: [{ itemId: 'i1', name: 'café', cents: 4000 }], unsortedCents: 1500, ignoredCents: 500 })])
    expect(html).toMatch(/<summary.*Epicerie.*60 €.*<\/summary>.*café.*40 €.*Libellés à ranger.*15 €.*Libellés ignorés.*5 €/)
    expect([...html.matchAll(/href="([^"]*)"/g)].map((m) => m[1])).toEqual(['/habitudes/i1', '/ranger'])
  })
  it('does not name what there is not', () => {
    const html = shown([place('', 100)])
    expect(html).toContain('Sans rayon')
    expect(html).not.toMatch(/Libellés/)
  })
})
