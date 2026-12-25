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
            <span className="w-full rounded-t-lg bg-primary" style={{ height: `${Math.max(2, (m.cents / most) * 100)}%` }} />
          </span>
          <span className="text-text-muted">{monthName(m.name)}</span>
        </li>
      ))}
    </ol>
  )
}
