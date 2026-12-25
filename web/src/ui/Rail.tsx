import { useLayoutEffect, useRef, useState, type KeyboardEvent } from 'react'
import { Link } from 'react-router'
import type { Receipt } from '../api/client'
import { money, t } from '../i18n'

const longest = 240
const shortest = 28

/** Oldest first, one group per month of purchase. */
export function byMonth(receipts: Receipt[]): { month: string; receipts: Receipt[] }[] {
  const groups: { month: string; receipts: Receipt[] }[] = []
  for (const r of [...receipts].reverse()) {
    const month = t.receipts.month(r.purchasedAt)
    const last = groups.at(-1)
    if (last?.month === month) last.receipts.push(r)
    else groups.push({ month, receipts: [r] })
  }
  return groups
}

/** The receipts hang from a rail: the longer the paper, the higher the total. */
export function Rail({ receipts, department }: { receipts: Receipt[]; department: string }) {
  const frame = useRef<HTMLDivElement>(null)
  const newest = receipts[0]?.number ?? ''
  const [current, setCurrent] = useState(newest)
  // The keyboard enters the rail once, then moves with the arrows.
  const entry = receipts.some((r) => r.number === current) ? current : newest
  const shown = receipts.find((r) => r.number === entry)
  const most = Math.max(...receipts.map((r) => r.totalCents), 1)

  useLayoutEffect(() => {
    if (frame.current) frame.current.scrollLeft = frame.current.scrollWidth
  }, [newest])

  const move = (event: KeyboardEvent) => {
    const strips = [...(frame.current?.querySelectorAll('a') ?? [])]
    const at = strips.findIndex((s) => s === document.activeElement)
    const target = { ArrowLeft: at - 1, ArrowRight: at + 1, Home: 0, End: strips.length - 1 }[event.key]
    if (target === undefined || at < 0) return
    event.preventDefault()
    strips[target]?.focus()
  }

  return (
    <div className="flex flex-col gap-2">
      {shown && (
        <p className="flex justify-between gap-3">
          <span className="font-semibold">{t.scans.date(shown.purchasedAt)}</span>
          <span className="tabular-nums">{money(shown.totalCents)}</span>
        </p>
      )}
      <div ref={frame} onKeyDown={move} role="group" aria-label={t.receipts.rail} className="-mx-5 overflow-x-auto px-5 pb-2">
        <ol className="flex w-max min-w-full">
          {byMonth(receipts).map((group) => (
            <li key={group.month}>
              <h3 className="pr-4 text-sm whitespace-nowrap text-text-muted">{group.month}</h3>
              <ol className="mt-1 flex items-start gap-1 border-t-6 border-primary pr-4" style={{ minHeight: longest + 16 }}>
                {group.receipts.map((r) => (
                  <li key={r.number}>
                    <Link
                      to={`/administration/tickets/${encodeURIComponent(r.number)}`}
                      tabIndex={r.number === entry ? 0 : -1}
                      aria-label={t.receipts.strip(r)}
                      onFocus={() => setCurrent(r.number)}
                      onPointerEnter={() => setCurrent(r.number)}
                      className="group flex w-7 flex-col items-center"
                    >
                      <span className="h-2 w-1 bg-primary" />
                      <Strip receipt={r} department={department} height={Math.max(shortest, (r.totalCents / most) * longest)} current={r.number === entry} />
                    </Link>
                  </li>
                ))}
              </ol>
            </li>
          ))}
        </ol>
      </div>
    </div>
  )
}

function Strip({ receipt, department, height, current }: { receipt: Receipt; department: string; height: number; current: boolean }) {
  return (
    <span className={current ? 'drop-shadow-current' : 'drop-shadow-paper'}>
      <span className="relative flex w-6 flex-col gap-0.5 bg-surface p-0.5 pb-2 paper" style={{ height }}>
        {receipt.departments.map((d) => (
          <span
            key={d.name}
            className={`min-h-0 ${receipt.invalidated ? 'hatched' : d.name === department ? 'bg-highlight' : department ? 'bg-muted' : 'bg-primary/35'}`}
            style={{ flex: `${Math.max(0, d.cents)} 1 0` }}
          />
        ))}
        {receipt.invalidated && (
          <svg className="absolute inset-0 size-full" viewBox="0 0 10 10" preserveAspectRatio="none" aria-hidden="true">
            <path d="M1 1l8 8M9 1l-8 8" stroke="var(--color-alert)" strokeWidth="2.5" vectorEffect="non-scaling-stroke" />
          </svg>
        )}
      </span>
    </span>
  )
}
