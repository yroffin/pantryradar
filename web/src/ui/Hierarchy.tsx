import type { ReactNode } from 'react'
import { t } from '../i18n'
import { colourOf, FullJar } from './Jar'
import { Levelled, type Level } from './Level'
import { Pack } from './Pack'

/** From an aisle down to the receipt, with the shapes of the map. */
export function Hierarchy() {
  const e = t.guide.example
  return (
    <figure className="flex flex-col items-center">
      <div className="w-full rounded-2xl bg-surface p-4 ring-2 ring-border">
        <Named level="aisle"><span className="text-xl font-bold">{e.aisle}</span></Named>
        <div className="mt-3 rounded-xl border-2 border-dashed border-text-muted/50 p-3">
          <div className="flex items-center gap-3">
            <FullJar colour={colourOf(e.family)} size={44} />
            <Named level="family"><span className="text-lg font-semibold">{e.family}</span></Named>
          </div>
          <ul className="mt-3 grid grid-cols-2 gap-2">
            {e.products.map((p) => (
              <li key={p.name} className="min-w-0 rounded-lg bg-muted p-2.5">
                <div className="flex items-center gap-2">
                  <span className="shrink-0"><Pack colour={colourOf(e.family)} size={30} /></span>
                  <Named level="product"><span className="font-semibold break-words">{p.name}</span></Named>
                </div>
                <div className="mt-2 border-t border-border pt-2">
                  <Named level="label"><span className="font-mono text-xs break-words">{p.label}</span></Named>
                </div>
              </li>
            ))}
          </ul>
        </div>
      </div>
      <svg width="24" height="44" viewBox="0 0 24 44" fill="none" stroke="var(--color-primary)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
        <path d="M12 42V4M5 11l7-7 7 7" />
      </svg>
      <div className="w-full max-w-72 drop-shadow-paper">
        <div className="bg-surface px-5 pt-4 pb-7 paper">
          <Named level="receipt"><span className="font-semibold">{e.shop}</span></Named>
          <ul className="mt-2 border-t-2 border-dashed border-border pt-2 font-mono text-xs">
            {e.lines.map((l) => (
              <li key={l.label} className={`flex justify-between gap-3 px-1.5 py-1 ${e.products.some((p) => p.label === l.label) ? 'rounded bg-highlight text-on-highlight' : 'text-text-muted'}`}>
                <span className="min-w-0 break-words">{l.label}</span><span>{l.price}</span>
              </li>
            ))}
          </ul>
        </div>
      </div>
      <figcaption className="mt-3 text-center text-sm text-text-muted">{t.guide.caption}</figcaption>
    </figure>
  )
}

/** The receipt is where labels come from, not a level: it has no icon. */
function Named({ level, children }: { level: Level | 'receipt'; children: ReactNode }) {
  const name = t.guide.levels[level]
  return (
    <p className="flex min-w-0 flex-col leading-tight">
      <span className="text-xs font-semibold text-primary">{level === 'receipt' ? name : <Levelled level={level} size={14}>{name}</Levelled>}</span>
      {children}
    </p>
  )
}
