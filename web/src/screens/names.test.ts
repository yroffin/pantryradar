import { describe, expect, it } from 'vitest'
import type { LabelUse } from '../api/client'
import { t } from '../i18n'
import { currentLabel, fold, namesOf } from './names'

const label = (name: string): LabelUse => ({
  label: name, department: 'OEUFS', count: 1, last: '', product: 'œufs x12', family: 'œufs', toCheck: ['x'],
  similar: [{ product: 'œufs x6', family: 'œufs' }],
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

describe('the list', () => {
  it('names the product to buy', () => {
    expect(t.list.line('œufs', 'œufs x12')).toBe('œufs (œufs x12)')
    expect(t.list.line('miel', '')).toBe('miel')
    expect(t.list.line('miel', 'miel')).toBe('miel')
  })
})
