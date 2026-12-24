import { describe, expect, it } from 'vitest'
import { at, countedIn, dayOf, dayText, extremes, hasCurve, lastYear, pricePoints, priceScale, purchaseDays, quantityScale, timeTicks, today } from './history'

const span = (start: string, end: string) => ({ start: at(start), end: at(end) })
const plain = (s: string | undefined) => s?.replace(/\s/g, ' ')

describe('the time axis', () => {
  it('has a line at each start of month, named with its year first and in January', () => {
    const ticks = timeTicks(lastYear('2026-12-24'))
    expect(ticks.map((k) => dayOf(k.at))).toEqual(['01', '02', '03', '04', '05', '06', '07', '08', '09', '10', '11', '12'].map((m) => `2026-${m}-01`))
    const named = timeTicks(lastYear('2026-05-10')).filter((k) => k.label)
    expect(named.map((k) => [k.label, k.year])).toEqual([['juil.', '2025'], ['sept.', ''], ['nov.', ''], ['janv.', '2026'], ['mars', ''], ['mai', '']])
  })
  it('knows the day in Paris, before and after the changes of clock', () => {
    expect(today(new Date('2026-07-31T22:30:00Z'))).toBe('2026-08-01')
    expect(today(new Date('2026-12-31T22:30:00Z'))).toBe('2026-12-31')
    expect(today(new Date('2026-12-31T23:30:00Z'))).toBe('2027-01-01')
  })
  it('is in weeks, months or quarters', () => {
    const weeks = timeTicks(span('2026-03-04', '2026-04-20'))
    expect(weeks.map((k) => dayOf(k.at))).toEqual(['2026-03-09', '2026-03-16', '2026-03-23', '2026-03-30', '2026-04-06', '2026-04-13', '2026-04-20'])
    expect(weeks[0]).toMatchObject({ label: '9 mars', year: '2026' })
    expect(timeTicks(span('2025-01-10', '2026-06-20'))).toHaveLength(17)
    expect(timeTicks(span('2024-02-10', '2026-06-20')).map((k) => dayOf(k.at).slice(5))).toEqual(['04-01', '07-01', '10-01', '01-01', '04-01', '07-01', '10-01', '01-01', '04-01'])
  })
  it('shows both ends of a history of a few days', () => {
    expect(timeTicks(span('2026-03-04', '2026-03-06')).map((k) => k.label)).toEqual(['4 mars', '6 mars'])
  })
  it('never has more than seven names, and keeps January', () => {
    for (const from of ['2015-02-01', '2020-03-15', '2024-08-20', '2025-01-02', '2025-09-30', '2026-04-01']) {
      const named = timeTicks(span(from, '2026-12-24')).filter((k) => k.label)
      expect(named.length).toBeGreaterThan(1)
      expect(named.length).toBeLessThanOrEqual(7)
    }
  })
})

describe('the purchases', () => {
  const bought = [{ on: '2025-12-20', quantity: 1 }, { on: '2025-12-24', quantity: 2 }, { on: '2026-03-28', quantity: 1 }, { on: '2026-03-30', quantity: 10 }]
  it('are those of the last twelve months, at their date', () => {
    const days = purchaseDays(bought, lastYear('2026-12-24'))
    expect(days.map((d) => dayOf(d.at))).toEqual(['2025-12-24', '2026-03-28', '2026-03-30'])
    expect(purchaseDays(bought, lastYear('2028-01-01'))).toEqual([])
  })
  it('tell the quantity and the days since the previous one, even across a change of clock', () => {
    const days = purchaseDays(bought, lastYear('2026-12-24'))
    expect(days[0]?.text).toBe('2 achetés, 4 jours après le précédent')
    expect(days[2]?.text).toBe('10 achetés, 2 jours après le précédent')
    expect(purchaseDays(bought, lastYear('2025-12-31'))[0]?.text).toBe('1 acheté')
  })
  it('are counted in packs of the product when they are not plain pieces', () => {
    expect(countedIn({ name: 'œufs x6', perKilo: false, bought })).toBe('')
    expect(countedIn({ name: 'bananes', perKilo: true, bought: [{ on: '2026-01-01', quantity: 1 }] })).toBe('bananes')
    expect(countedIn({ name: 'bananes', perKilo: false, bought: [{ on: '2026-01-01', quantity: 0.9 }] })).toBe('bananes')
    expect(purchaseDays([{ on: '2026-01-01', quantity: 1.5 }], lastYear('2026-12-24'), 'bananes')[0]?.text).toBe('1,5 × bananes')
  })
  it('have a scale from zero, that no quantity exceeds', () => {
    expect(quantityScale([1])).toEqual({ domain: [0, 1], ticks: [0, 1] })
    expect(quantityScale([2, 10])).toEqual({ domain: [0, 10], ticks: [0, 5, 10] })
    expect(quantityScale([2.5]).domain).toEqual([0, 3])
  })
})

describe('the prices', () => {
  const prices = [{ on: '2026-01-05', cents: 200 }, { on: '2026-02-05', cents: 210 }, { on: '2026-02-05', cents: 210 }, { on: '2026-03-05', cents: 189 }]
  it('tell the change since the previous one', () => {
    expect(pricePoints(prices, false).map((p) => plain(p.text))).toEqual([
      '2,00 €', '2,10 €, +0,10 € (+5 %) depuis le précédent', '2,10 €, même prix que le précédent', '1,89 €, -0,21 € (-10 %) depuis le précédent'])
    expect(plain(pricePoints(prices, true)[0]?.text)).toBe('2,00 € au kilo')
  })
  it('of one day are told together', () => {
    const points = pricePoints(prices, false)
    expect(dayText(points, at('2026-02-05'))).toMatchObject({ date: '5 février 2026', lines: [points[1]?.text, points[2]?.text] })
    expect(dayText(points, at('2026-02-06'))).toBeUndefined()
  })
  it('need two days to draw a curve', () => {
    expect(hasCurve(prices)).toBe(true)
    expect(hasCurve(prices.slice(1, 3))).toBe(false)
    expect(hasCurve([])).toBe(false)
  })
  it('have their lowest and highest, unless they never changed', () => {
    expect(extremes(pricePoints(prices, false))).toMatchObject({ low: { cents: 189 }, high: { cents: 210, on: '2026-02-05' } })
    expect(extremes(pricePoints(prices.slice(1, 3), false))).toBeUndefined()
  })
  it('have a scale of round values that spans 10 % at least', () => {
    const flat = priceScale([200, 200])
    expect((flat.domain[0] + flat.domain[1]) / 2).toBe(200)
    expect(flat.domain[1] - flat.domain[0]).toBeGreaterThanOrEqual(20)
    expect(flat.ticks).toEqual([190, 195, 200, 205, 210])
    for (const cents of [[9], [189, 210], [200, 201], [1099, 2450]]) {
      const { domain, ticks } = priceScale(cents)
      expect(ticks.length).toBeGreaterThan(1)
      expect(domain[0]).toBeLessThan(Math.min(...cents))
      expect(domain[1]).toBeGreaterThan(Math.max(...cents))
    }
  })
})
