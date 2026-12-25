import { describe, expect, it } from 'vitest'
import type { PlacedReceipt, ReceiptLine } from '../api/client'
import { byMonth } from '../ui/Rail'
import { sections, spending } from './Receipts'

const receipt = (number: string, purchasedAt: string, invalidated = false): PlacedReceipt => ({
  number, purchasedAt, store: 's', retailer: 'u', banner: '', channel: 'shop_mail', totalCents: 300, lineCount: 2, pieces: 2, invalidated, problem: '',
  places: [{ name: 'OEUFS', cents: 100 }, { name: 'DIVERS', cents: 200 }],
})

describe('receipts', () => {
  it('hang from the oldest to the newest, by month in Paris', () => {
    const groups = byMonth([receipt('c', '2026-12-01T10:00:00Z'), receipt('b', '2026-11-30T23:30:00Z'), receipt('a', '2026-11-02T10:00:00Z')])
    expect(groups.map((g) => g.receipts.map((r) => r.number))).toEqual([['a'], ['b', 'c']])
  })
  it('do not count once invalidated', () => {
    expect(spending([receipt('a', '2026-12-01T10:00:00Z'), receipt('b', '2026-12-02T10:00:00Z', true)])).toEqual([
      { name: 'DIVERS', cents: 200 }, { name: 'OEUFS', cents: 100 },
    ])
  })
  it('keep the printed order of the lines', () => {
    const line = (department: string, label: string): ReceiptLine => ({ department, label, cents: 1, quantity: 1, weightGrams: 0, unitPriceCents: 1 })
    const out = sections([line('A', '1'), line('A', '2'), line('B', '3'), line('A', '4')])
    expect(out.map((s) => s.lines.map((l) => l.label).join(''))).toEqual(['12', '3', '4'])
  })
})
