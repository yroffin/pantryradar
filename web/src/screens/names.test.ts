import { describe, expect, it } from 'vitest'
import type { LabelUse } from '../api/client'
import { t } from '../i18n'
import { currentLabel, fold, namesOf, nextBatch, stillWaiting } from './names'

const label = (name: string): LabelUse => ({
  label: name, department: 'OEUFS', count: 1, last: '', product: 'œufs x12', family: 'œufs', toCheck: ['x'], familyToCheck: false,
  similar: [{ product: 'œufs x6', family: 'œufs' }],
  retailers: ['u'],
})
const products = [{ product: 'œufs x6', family: 'œufs' }, { product: 'beurre doux 250g', family: 'beurre' }]

describe('names of a label', () => {
  it('are compared whatever the case and the accents', () => {
    expect(fold('  Œufs   Fermière ')).toBe('oeufs fermiere')
  })
  it('are the suggested ones until someone types', () => {
    expect(namesOf(label('A'), { label: '' }, products)).toMatchObject({ product: 'œufs x12', family: 'œufs', known: false, toCheck: ['x'] })
  })
  it('survive a refresh, but not the next label', () => {
    const draft = { label: 'A', product: 'œufs bio x12', family: 'oeufs bio' }
    expect(namesOf({ ...label('A'), product: 'autre' }, draft, products)).toMatchObject({ product: 'œufs bio x12', family: 'oeufs bio' })
    expect(namesOf(label('B'), draft, products).product).toBe('œufs x12')
  })
  it('take the family of a known product', () => {
    expect(namesOf(label('A'), { label: 'A', product: 'BEURRE DOUX 250G', family: 'autre' }, products)).toMatchObject({ family: 'beurre', known: true })
  })
  it('tell a family to check until someone types one', () => {
    const guessed = { ...label('A'), familyToCheck: true }
    expect(namesOf(guessed, { label: 'A' }, products).familyToCheck).toBe(true)
    expect(namesOf(guessed, { label: 'A', family: 'œufs' }, products).familyToCheck).toBe(false)
    expect(namesOf(guessed, { label: 'A', product: 'œufs x6' }, products).familyToCheck).toBe(false)
  })
  it('show the products close to what is typed', () => {
    const near = (product: string) => namesOf(label('A'), { label: 'A', product }, products).similar.map((p) => p.product)
    expect(near('be')).toEqual(['beurre doux 250g'])
    expect(near('oeuf bio')).toEqual(['œufs x6'])
    expect(near('')).toEqual(['œufs x6'])
  })
  it('start with the label asked for', () => {
    const waiting = [label('A'), label('B')]
    expect(currentLabel(waiting, 'B')?.label).toBe('B')
    expect(currentLabel(waiting, 'gone')?.label).toBe('A')
  })
})

describe('a batch', () => {
  const ready = (name: string): LabelUse => ({ ...label(name), toCheck: [] })
  const many = Array.from({ length: 120 }, (_, i) => ready(`L${i}`))
  const none = new Set<string>()
  it('holds every ready label, the most bought first', () => {
    expect(nextBatch(many, none)).toEqual(many.map((l) => l.label))
  })
  it('starts with the words to check', () => {
    const doubtful = (name: string): LabelUse => ({ ...ready(name), toCheck: ['dauph'] })
    expect(nextBatch([ready('A'), doubtful('B'), ready('C'), doubtful('D')], none)).toEqual(['B', 'D', 'A', 'C'])
  })
  it('starts with the families to check too', () => {
    expect(nextBatch([ready('A'), { ...ready('B'), familyToCheck: true }], none)).toEqual(['B', 'A'])
  })
  it('leaves out a missing name and what was unticked', () => {
    const labels = [{ ...ready('no product'), product: '' }, { ...ready('no family'), family: '' }, ready('A'), ready('B'), ready('C')]
    expect(nextBatch(labels, new Set(['B']))).toEqual(['A', 'C'])
  })
  it('needs two labels', () => {
    expect(nextBatch([ready('A'), { ...ready('B'), family: '' }], none)).toEqual([])
    expect(nextBatch([], none)).toEqual([])
  })
  it('stays the same after a refresh, without what was sorted meanwhile', () => {
    const refreshed = [ready('new'), ready('C'), ready('A')]
    expect(stillWaiting(['A', 'B', 'C'], refreshed).map((l) => l.label)).toEqual(['A', 'C'])
  })
  it('is told in French', () => {
    expect(t.sort.batch(10)).toBe('Ranger ces 10 produits')
    expect(t.sort.refused('LAIT', 'sorted')).toContain('LAIT')
  })
})

describe('the list', () => {
  it('names the product to buy', () => {
    expect(t.list.line('œufs', 'œufs x12')).toBe('œufs (œufs x12)')
    expect(t.list.line('miel', '')).toBe('miel')
    expect(t.list.line('miel', 'miel')).toBe('miel')
  })
})
