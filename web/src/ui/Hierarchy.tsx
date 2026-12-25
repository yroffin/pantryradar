import type { ReactNode } from 'react'
import { t } from '../i18n'
import { colourOf, FullJar } from './Jar'
import { Pack } from './Pack'

/** From an aisle down to the receipt, with the shapes of the map. */
export function Hierarchy() {
  const e = t.guide.example
  return (
    <figure className="flex flex-col items-center">
      <div className="w-full rounded-2xl bg-surface p-4 ring-2 ring-border">
        <Level name={t.guide.levels.aisle}><span className="text-xl font-bold">{e.aisle}</span></Level>
        <div className="mt-3 rounded-xl border-2 border-dashed border-text-muted/50 p-3">
          <div className="flex items-center gap-3">
            <FullJar colour={colourOf(e.family)} size={44} />
            <Level name={t.guide.levels.family}><span className="text-lg font-semibold">{e.family}</span></Level>
          </div>
          <ul className="mt-3 grid grid-cols-2 gap-2">
            {e.products.map((p) => (
              <li key={p.name} className="min-w-0 rounded-lg bg-muted p-2.5">
                <div className="flex items-center gap-2">
                  <span className="shrink-0"><Pack colour={colourOf(e.family)} size={30} /></span>
                  <Level name={t.guide.levels.product}><span className="font-semibold break-words">{p.name}</span></Level>
                </div>
                <div className="mt-2 border-t border-border pt-2">
                  <Level name={t.guide.levels.label}><span className="font-mono text-xs break-words">{p.label}</span></Level>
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
          <Level name={t.guide.levels.receipt}><span className="font-semibold">{e.shop}</span></Level>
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

function Level({ name, children }: { name: string; children: ReactNode }) {
  return (
    <p className="flex min-w-0 flex-col leading-tight">
      <span className="text-xs font-semibold text-primary">{name}</span>
      {children}
    </p>
  )
}
