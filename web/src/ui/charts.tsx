import { about, monthName } from '../i18n'
import type { Amount } from '../api/client'

export function MonthBars({ months }: { months: Amount[] }) {
  const most = Math.max(...months.map((m) => m.cents), 1)
  return (
    <ol className="grid grid-flow-col auto-cols-fr items-end gap-2">
      {months.map((m) => (
        <li key={m.name} className="flex flex-col items-center gap-1 text-sm">
          <span className="font-semibold tabular-nums">{about(m.cents)}</span>
          <span className="flex h-28 w-full items-end">
            <span className="w-full rounded-t-lg bg-cobalt" style={{ height: `${Math.max(2, (m.cents / most) * 100)}%` }} />
          </span>
          <span className="text-slate">{monthName(m.name)}</span>
        </li>
      ))}
    </ol>
  )
}

const dayMs = 86_400_000
const at = (iso: string) => Date.parse(`${iso}T00:00:00Z`)

/** One mark per purchase over the last twelve months: regular marks, regular rhythm. */
export function Timeline({ bought, label }: { bought: { on: string; quantity: number }[]; label: string }) {
  const end = Date.now()
  const start = end - 365 * dayMs
  const recent = bought.filter((b) => at(b.on) >= start)
  return (
    <svg viewBox="0 0 320 44" className="w-full" role="img" aria-label={label}>
      <line x1="0" y1="40" x2="320" y2="40" stroke="var(--color-cobalt)" strokeWidth="3" />
      {recent.map((b) => {
        const height = Math.min(34, 14 + b.quantity * 8)
        return <rect key={b.on} x={4 + ((at(b.on) - start) / (end - start)) * 308} y={40 - height} width="7" height={height} rx="2" fill="var(--color-butter)" stroke="var(--color-cobalt)" strokeWidth="1.5" />
      })}
    </svg>
  )
}

export function PriceLine({ prices, label }: { prices: { on: string; cents: number }[]; label: string }) {
  const values = prices.map((p) => p.cents)
  const low = Math.min(...values)
  const spread = Math.max(...values) - low || 1
  const first = at(prices[0]?.on ?? '')
  const length = at(prices.at(-1)?.on ?? '') - first || 1
  const points = prices.map((p) => `${6 + ((at(p.on) - first) / length) * 308},${50 - ((p.cents - low) / spread) * 40}`)
  return (
    <svg viewBox="0 0 320 60" className="w-full" role="img" aria-label={label}>
      <polyline points={points.join(' ')} fill="none" stroke="var(--color-cobalt)" strokeWidth="3" strokeLinejoin="round" strokeLinecap="round" />
      <circle cx={points.at(-1)?.split(',')[0]} cy={points.at(-1)?.split(',')[1]} r="5" fill="var(--color-butter)" stroke="var(--color-cobalt)" strokeWidth="2.5" />
    </svg>
  )
}
