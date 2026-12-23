import { describe, expect, it } from 'vitest'
import { department, duration, plural, t } from './i18n'

describe('texts', () => {
  it('uses the French plural', () => {
    expect(plural(0, 'jour', 'jours')).toBe('0 jour')
    expect(plural(1, 'jour', 'jours')).toBe('1 jour')
    expect(plural(2, 'jour', 'jours')).toBe('2 jours')
  })
  it('gives durations in a natural unit', () => {
    expect([1, 13, 14, 25, 62].map(duration)).toEqual(['1 jour', '13 jours', '2 semaines', '4 semaines', '2 mois'])
  })
  it('names what runs out', () => {
    expect(t.pantry.missing(['beurre', 'café'], 0)).toBe('Bientôt fini : beurre et café')
    expect(t.pantry.missing(['beurre', 'café', 'lait'], 2)).toBe('Bientôt fini : beurre, café, lait et 2 autres')
  })
  it('writes departments in lower case', () => {
    expect(department('LAITS ET DERIVES')).toBe('Laits et derives')
  })
  it('does not name the identity provider on the sign-in button', () => {
    expect(t.login.signIn).not.toMatch(/google/i)
  })
  it('tells price changes', () => {
    expect(t.item.priceChange(200, 212, '2026-03-01')).toContain('+6 % depuis le 1 mars 2026')
    expect(t.item.priceChange(200, 200, '2026-03-01')).toContain('stable')
  })
})
