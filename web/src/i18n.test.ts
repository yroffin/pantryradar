import { describe, expect, it } from 'vitest'
import type { Scan } from './api/client'
import { department, duration, every, plural, t } from './i18n'

describe('texts', () => {
  it('uses the French plural', () => {
    expect(plural(0, 'jour', 'jours')).toBe('0 jour')
    expect(plural(1, 'jour', 'jours')).toBe('1 jour')
    expect(plural(2, 'jour', 'jours')).toBe('2 jours')
  })
  it('gives durations in a natural unit', () => {
    expect([1, 13, 14, 25, 62].map(duration)).toEqual(['1 jour', '13 jours', '2 semaines', '4 semaines', '2 mois'])
  })
  it('tells how often', () => {
    expect([1, 5, 21, 62].map(every)).toEqual(['tous les jours', 'tous les 5 jours', 'toutes les 3 semaines', 'tous les 2 mois'])
    expect(t.item.rhythm(21)).toBe('Il en faut toutes les 3 semaines environ')
  })
  it('counts families where a family is meant', () => {
    expect(t.pantry.review(4)).toBe('Vérifier 4 familles')
    expect([0, 1, 2].map(t.review.added)).toEqual(['Aucune famille ajoutée à la liste.', '1 famille ajoutée à la liste.', '2 familles ajoutées à la liste.'])
  })
  it('names what runs out', () => {
    expect(t.pantry.missing(['beurre', 'café'], 0)).toBe('beurre et café')
    expect(t.pantry.missing(['beurre', 'café', 'lait'], 2)).toBe('beurre, café, lait et 2 autres')
  })
  it('counts the products of a jar', () => {
    expect(t.pantry.followed(1)).toBe('1 produit suivi')
    expect(t.pantry.followed(3)).toBe('3 produits suivis')
    expect(t.pantry.followedIn('beurre', 3)).toBe('beurre : 3 produits suivis')
  })
  it('writes departments in lower case', () => {
    expect(department('LAITS ET DERIVES')).toBe('Laits et derives')
  })
  it('never shows an empty department', () => {
    expect(department('épicerie')).toBe('Épicerie')
    expect(department('')).toBe('Sans rayon')
    expect(t.sort.seen(2, '')).toBe('Acheté 2 fois, sans rayon')
    expect(t.sort.seen(2, 'OEUFS')).toBe('Acheté 2 fois, rayon Oeufs')
  })
  it('tells the source of a receipt', () => {
    expect(t.receipts.store({ retailer: 'carrefour', banner: 'market', store: '0001' })).toBe('Carrefour Market, magasin 0001')
    expect(t.receipts.store({ retailer: 'u', banner: '', store: '0001' })).toBe('Magasins U, magasin 0001')
    expect(t.receipts.source({ retailer: 'carrefour', banner: 'express', channel: 'forwarded' })).toBe('Carrefour Express. Transféré par le foyer.')
    expect(t.receipts.source({ retailer: 'u', channel: 'shop_mail' })).toBe('Magasins U. Envoyé par l’enseigne.')
    expect(t.receipts.source({ retailer: '', channel: 'forwarded' })).toBe('Enseigne inconnue. Transféré par le foyer.')
    expect(t.sort.seenAt(['carrefour', 'u'])).toBe('Carrefour et Magasins U')
  })
  it('does not name the identity provider on the sign-in button', () => {
    expect(t.login.signIn).not.toMatch(/google/i)
  })
  it('tells the price of a single purchase', () => {
    expect(t.item.boughtOnce(189, '2026-03-03')).toMatch(/^1,89\s€, acheté une seule fois, le 3 mars 2026$/)
  })
  it('tells price changes', () => {
    expect(t.item.priceChange(200, 212, '2026-03-01')).toContain('+6 % depuis le 1 mars 2026')
    expect(t.item.priceChange(200, 200, '2026-03-01')).toContain('stable')
  })
  it('describes the lines of a receipt', () => {
    const line = { department: 'D', label: 'A', cents: 448, quantity: 2, weightGrams: 0, unitPriceCents: 224 }
    const plain = (text: string) => text.replace(/\s/g, ' ')
    expect(plain(t.receipts.quantity(line))).toBe('2 × 2,24 €')
    expect(plain(t.receipts.quantity({ ...line, weightGrams: 840, unitPriceCents: 3020 }))).toBe('0,840 kg × 30,20 € le kilo')
  })
  it('tells how a collection went', () => {
    const scan: Scan = {
      id: 'x', origin: 'app', status: 'done', startedAt: '2026-12-23T22:15:00Z', ms: 900, error: '',
      steps: [{ name: 'read', state: 'running', ms: 0 }],
      found: 41, new: 40, read: 11, unreadable: 1, imported: 0, known: 0, removed: 0, reread: 0, stillInvalid: 0,
    }
    expect(t.scans.date(scan.startedAt)).toBe('23 décembre à 23:15')
    expect(t.scans.outcome({ ...scan, status: 'incomplete' })).toBe(', aucun nouveau ticket, 1 illisible')
    expect(t.scans.outcome({ ...scan, status: 'failed', unreadable: 0 })).toBe('')
    expect(t.scans.outcome({ ...scan, reread: 2, stillInvalid: 1 })).toBe(', aucun nouveau ticket, 2 relus, 1 illisible, 1 à revoir')
    expect(t.scans.detail('read', scan)).toBe('12 sur 40')
    expect(t.scans.detail('read', { ...scan, reread: 2, stillInvalid: 1 })).toBe('12 sur 40, 2 tickets relus, 1 ticket n’a pas pu être relu')
    expect(t.scans.detail('search', scan)).toBe('41 tickets trouvés, 40 nouveaux')
    expect([900, 1000, 59_000, 120_000, 125_000].map(t.scans.duration)).toEqual([
      'moins d’une seconde', '1 seconde', '59 secondes', '2 minutes', '2 minutes 5 secondes',
    ])
  })
})
