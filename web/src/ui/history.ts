import { dayWithYear, monthLabel, shortDate, t } from '../i18n'

// What the charts of Produit draw and say. Days are 'YYYY-MM-DD', already in Europe/Paris; on the
// time axis they are midnights UTC, so that a change of clock never moves one.

export interface Bought { on: string; quantity: number }
export interface Price { on: string; cents: number }

const dayMs = 86_400_000
export const at = (on: string) => Date.parse(`${on.slice(0, 10)}T00:00:00Z`)
export const dayOf = (ms: number) => new Date(ms).toISOString().slice(0, 10)

const parisDate = new Intl.DateTimeFormat('en-CA', { year: 'numeric', month: '2-digit', day: '2-digit', timeZone: 'Europe/Paris' })
export const today = (now = new Date()) => parisDate.format(now)

export interface Span { start: number; end: number }

/** The twelve months up to a day, included. */
export function lastYear(until: string): Span {
  const start = new Date(at(until))
  start.setUTCFullYear(start.getUTCFullYear() - 1)
  return { start: start.getTime(), end: at(until) }
}

export interface PurchaseDay { at: number; on: string; quantity: number; text: string }

/** The shopping days of a period, with the days since the previous one, itself maybe older. */
export function purchaseDays(bought: Bought[], { start, end }: Span, usual = ''): PurchaseDay[] {
  return bought
    .map((b, i) => {
      const previous = bought[i - 1]
      const since = previous && Math.round((at(b.on) - at(previous.on)) / dayMs)
      const text = [t.item.quantity(b.quantity, usual), since === undefined ? '' : t.item.sincePrevious(since)]
      return { at: at(b.on), on: b.on, quantity: b.quantity, text: text.filter(Boolean).join(', ') }
    })
    .filter((d) => d.at >= start && d.at <= end)
}

/** The product the quantities are counted in, when they are not plain pieces of a single one. */
export function countedIn(bought: Bought[], products: { name: string }[]): string {
  const plain = products.length < 2 && bought.every((b) => Number.isInteger(b.quantity))
  return plain ? '' : (products[0]?.name ?? '')
}

export interface PricePoint { at: number; on: string; cents: number; text: string }

export function pricePoints(prices: Price[], perKilo: boolean): PricePoint[] {
  return prices.map((p, i) => {
    const previous = prices[i - 1]
    const text = [t.item.priceOf(p.cents, perKilo), previous ? t.item.sinceLastPrice(previous.cents, p.cents) : '']
    return { at: at(p.on), on: p.on, cents: p.cents, text: text.filter(Boolean).join(', ') }
  })
}

/** A curve needs two different days. */
export const hasCurve = (prices: Price[]) => new Set(prices.map((p) => p.on)).size > 1

export interface Tick { at: number; label: string; year: string }

/** Grid lines of a time axis: weeks (on Mondays) under 2 months, months up to 18, quarters beyond.
 *  Every tick is a line; only some have a label, seven at most, so that they fit on a phone. */
export function timeTicks({ start, end }: Span): Tick[] {
  const days = (end - start) / dayMs
  const weekly = days < 61
  let lines: { at: number; index: number }[] = []
  if (days < 14) {
    lines = [{ at: start, index: 0 }, { at: end, index: 1 }]
  } else if (weekly) {
    const monday = start + ((8 - new Date(start).getUTCDay()) % 7) * dayMs
    for (let ms = monday; ms <= end; ms += 7 * dayMs) lines.push({ at: ms, index: lines.length })
  } else {
    const months = days > 550 ? 3 : 1
    const first = new Date(start)
    // Counted from January of year 0: one label in two, three, four or twelve always holds January.
    for (let index = Math.ceil((first.getUTCFullYear() * 12 + first.getUTCMonth()) / months); ; index++) {
      const ms = Date.UTC(Math.floor((index * months) / 12), (index * months) % 12, 1)
      if (ms > end) break
      if (ms >= start) lines.push({ at: ms, index })
    }
  }
  const quarterly = !weekly && days > 550
  const steps = quarterly ? [1, 2, 4, 8, 16, 40] : [1, 2, 3]
  const named = (step: number) => lines.filter((l) => l.index % step === 0)
  const step = steps.find((s) => named(s).length <= (weekly ? 5 : 7)) ?? steps.at(-1) ?? 1
  let year = ''
  return lines.map((l) => {
    if (l.index % step !== 0) return { at: l.at, label: '', year: '' }
    const now = dayOf(l.at).slice(0, 4)
    const changed = now !== year
    year = now
    return { at: l.at, label: weekly ? shortDate(dayOf(l.at)) : monthLabel(dayOf(l.at)), year: changed ? now : '' }
  })
}

export interface Scale { domain: [number, number]; ticks: number[] }

/** 1, 2 or 5 times a power of ten, never under one: cents and packs are whole. */
function roundStep(raw: number): number {
  const power = 10 ** Math.floor(Math.log10(Math.max(raw, 1)))
  return ([1, 2, 5].find((n) => n * power >= raw) ?? 10) * power
}

export function quantityScale(quantities: number[]): Scale {
  const most = Math.max(1, ...quantities)
  const step = roundStep(most / 4)
  const top = Math.ceil(most / step) * step
  return { domain: [0, top], ticks: Array.from({ length: top / step + 1 }, (_, i) => i * step) }
}

/** Round prices, around the ones paid. It spans 10 % at least: one cent is not a jump. */
export function priceScale(cents: number[]): Scale {
  const [low, high] = [Math.min(...cents), Math.max(...cents)]
  const span = Math.max(high - low, Math.abs(high) * 0.1, 4) * 1.4 // room for the two values written
  const middle = (low + high) / 2
  const domain: [number, number] = [middle - span / 2, middle + span / 2]
  const step = roundStep(span / 7)
  const ticks: number[] = []
  for (let c = Math.ceil(domain[0] / step) * step; c <= domain[1]; c += step) ticks.push(c)
  return { domain, ticks }
}

/** The lowest and the highest price, the latest of each. None when the price never changed. */
export function extremes(points: PricePoint[]): { low: PricePoint; high: PricePoint } | undefined {
  const [first] = points
  if (!first) return undefined
  let [low, high] = [first, first]
  for (const p of points) {
    if (p.cents <= low.cents) low = p
    if (p.cents >= high.cents) high = p
  }
  return low.cents === high.cents ? undefined : { low, high }
}

/** What a tooltip or a line of the detail says of a day. Two prices of one day are both told. */
export function dayText(entries: { at: number; on: string; text: string }[], ms: number): { date: string; lines: string[] } | undefined {
  const same = entries.filter((e) => e.at === ms)
  return same[0] && { date: dayWithYear(same[0].on), lines: same.map((e) => e.text) }
}
