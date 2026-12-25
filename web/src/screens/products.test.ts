import { beforeEach, describe, expect, it, vi } from 'vitest'
import { api, type PantryShelf, type ProductInsight } from '../api/client'
import { priceText, productShown, productToOrder, saveAnswer } from './products'

const product = (id: string, ...cents: number[]): ProductInsight => ({
  id, name: id, labels: [], sources: [], bought: [], perKilo: false, prices: cents.map((c, i) => ({ on: `2026-03-0${i + 1}`, cents: c })),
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

describe('the answer to a card of the review', () => {
  const card = (...ids: string[]): PantryShelf => ({
    item: { id: 'eggs', name: 'œufs', kind: 'cyclic', manualDays: 0 }, status: 'low', unitDays: 12, daysLeft: 0, level: 0,
    lastPurchase: '2026-03-01', purchases: 3, onList: false, review: true, products: ids.map((id) => ({ id, name: id, family: id })), department: '', aisleId: '', aisle: '', placed: false,
  })
  const add = vi.spyOn(api, 'add').mockResolvedValue()
  const signal = vi.spyOn(api, 'signal').mockResolvedValue()
  beforeEach(() => vi.clearAllMocks())

  it('takes the usual product when nothing is chosen', async () => {
    await saveAnswer(card('x12', 'x6'), 'take', '')
    expect(add).toHaveBeenCalledExactlyOnceWith('eggs', 'x12')
    expect(signal).not.toHaveBeenCalled()
  })
  it('takes the product chosen', async () => {
    await saveAnswer(card('x12', 'x6'), 'take', 'x6')
    expect(add).toHaveBeenCalledExactlyOnceWith('eggs', 'x6')
  })
  it('forgets what was chosen on another card', async () => {
    await saveAnswer(card('x12', 'x6'), 'take', 'butter')
    expect(add).toHaveBeenCalledExactlyOnceWith('eggs', 'x12')
  })
  it('gives no product when there was nothing to choose', async () => {
    await saveAnswer(card('x12'), 'take', '')
    await saveAnswer(card(), 'take', '')
    expect(add.mock.calls).toEqual([['eggs', undefined], ['eggs', undefined]])
  })
  it('only records the signal when there is some left', async () => {
    await saveAnswer(card('x12', 'x6'), 'keep', 'x6')
    expect(signal).toHaveBeenCalledExactlyOnceWith('eggs', 'still_have')
    expect(add).not.toHaveBeenCalled()
  })
})

describe('the product shown', () => {
  it('is the usual one at first, or when the other is gone', () => {
    expect(productShown(eggs, '')?.id).toBe('x12')
    expect(productShown(eggs, 'gone')?.id).toBe('x12')
    expect(productShown([], '')).toBeUndefined()
  })
  it('is the one chosen', () => {
    expect(productShown(eggs, 'x6')?.id).toBe('x6')
  })
})

describe('the price', () => {
  it('tells its change since the first purchase', () => {
    expect(priceText(product('x12', 380, 385, 389))).toContain('+2 % depuis le 1 mars 2026')
  })
  it('of a product bought once tells its date', () => {
    expect(priceText(product('x6', 215))).toContain('acheté une seule fois, le 1 mars 2026')
  })
  it('is not told without a purchase', () => {
    expect(priceText(product('x6'))).toBe('')
  })
})
