import { describe, expect, it } from 'vitest'
import type { ProductInsight } from '../api/client'
import { pricedProducts, productToOrder } from './products'

const product = (id: string, ...cents: number[]): ProductInsight => ({
  id, name: id, labels: [], perKilo: false, prices: cents.map((c, i) => ({ on: `2026-03-0${i + 1}`, cents: c })),
})
const eggs = [product('x12', 380, 385, 389), product('x6', 215)]

describe('the product to order', () => {
  it('is the usual one at first', () => {
    expect(productToOrder(eggs, '', '')).toBe('x12')
  })
  it('is the one the list asks for, until another is chosen', () => {
    expect(productToOrder(eggs, 'x6', '')).toBe('x6')
    expect(productToOrder(eggs, 'x6', 'x12')).toBe('x12')
  })
  it('is the usual one when the other is gone', () => {
    expect(productToOrder(eggs, 'gone', 'gone too')).toBe('x12')
  })
  it('is not asked under two products', () => {
    expect(productToOrder(eggs.slice(0, 1), '', '')).toBeUndefined()
    expect(productToOrder([], '', '')).toBeUndefined()
  })
})

describe('prices', () => {
  it('cover the products bought once, in the order of the page', () => {
    const [usual, once] = pricedProducts(eggs)
    expect(usual).toMatchObject({ id: 'x12', once: false })
    expect(usual?.text).toContain('+2 % depuis le 1 mars 2026')
    expect(once).toMatchObject({ id: 'x6', once: true })
    expect(once?.text).toContain('acheté une seule fois, le 1 mars 2026')
  })
  it('show the only product of a family, bought once', () => {
    expect(pricedProducts([product('x6', 215)])).toHaveLength(1)
  })
})
