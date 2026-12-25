import { about, t } from '../i18n'
import { MonthBars } from './charts'
import { colourOf, FullJar } from './Jar'
import { cardClass, Icon } from './kit'
import { Levelled } from './Level'
import { Legend, Mark } from './sketch'

// Small drawings of Habitudes and of the page of a family for the guide, with invented figures.

const e = t.guide.habits.example

export function TripsSketch() {
  return <div aria-hidden="true" className={`${cardClass} p-4`}><MonthBars months={e.months} /></div>
}

/** One aisle is unfolded. */
export function SpendingSketch() {
  const most = Math.max(...e.places.map((p) => p.cents))
  return (
    <div aria-hidden="true" className={`${cardClass} flex flex-col gap-3 p-4`}>
      {e.places.map((p) => (
        <div key={p.name}>
          <div className="flex items-center gap-2">
            <span className="flex-1"><Levelled level="aisle">{p.name}</Levelled></span>
            <span className="font-semibold tabular-nums">{about(p.cents)}</span>
            <span className={p.families.length > 0 ? 'rotate-180' : ''}><Icon name="down" size={18} /></span>
          </div>
          <div className="mt-1 h-3 rounded-full bg-muted"><div className="h-full rounded-full bg-highlight" style={{ width: `${(p.cents / most) * 100}%` }} /></div>
          {p.families.map((f) => (
            <div key={f.name} className="ml-4 flex gap-2 border-b border-border py-2 text-sm"><span className="flex-1"><Levelled level="family" size={16}>{f.name}</Levelled></span><span className="tabular-nums">{about(f.cents)}</span></div>
          ))}
        </div>
      ))}
    </div>
  )
}

/** Three purchases as far from each other, then the one expected. */
export function RhythmSketch() {
  const { family, bought, next, gap } = e.rhythm
  return (
    <div aria-hidden="true" className={`${cardClass} p-4 text-center text-xs`}>
      <div className="grid grid-cols-4">
        {[bought, bought, bought, next].map((text, i) => (
          <div key={i} className="relative flex flex-col items-center gap-2">
            <span className={i === 3 ? 'opacity-40' : ''}><FullJar colour={colourOf(family)} size={34} /></span>
            <span className={`relative z-1 size-3.5 rounded-full border-2 border-primary ${i === 3 ? 'bg-surface' : 'bg-primary'}`} />
            {i < 3 && (
              <span className="absolute top-14 left-1/2 w-full">
                <span className={`block border-t-2 border-primary ${i === 2 ? 'border-dashed' : ''}`} />
                <span className="mt-2.5 block text-text-muted">{gap}</span>
              </span>
            )}
            <span className="mt-4 font-semibold">{text}</span>
          </div>
        ))}
      </div>
    </div>
  )
}

/** The page of a family, from top to bottom, numbered as in the legend under it. */
export function FamilySketch() {
  const block = 'relative rounded-lg p-3 ring-1 ring-border'
  const f = e.family
  return (
    <figure className="flex flex-col gap-4">
      <div aria-hidden="true" className="flex flex-col gap-3.5 rounded-2xl bg-surface p-4 text-sm ring-2 ring-border">
        <div className={`${block} flex items-center gap-3`}>
          <Mark n={1} />
          <FullJar colour={colourOf(f.name)} size={40} />
          <span className="leading-tight">
            <span className="block text-xs text-text-muted"><Levelled level="family" size={14}>{t.item.level(f.aisle)}</Levelled></span>
            <span className="block text-lg font-bold">{f.name}</span>
            <span className="block text-xs text-text-muted">{t.item.rhythm(21)}</span>
          </span>
        </div>
        <div className={`${block} grid grid-cols-2 gap-2 text-center text-xs font-semibold`}>
          <Mark n={2} />
          <span className="rounded-full bg-primary px-2 py-1.5 text-on-primary">{t.item.ranOut}</span>
          <span className="rounded-full px-2 py-1.5 text-primary ring-1 ring-primary ring-inset">{t.item.elsewhere}</span>
        </div>
        <div className={`${block} flex flex-wrap gap-1.5 text-xs`}>
          <Mark n={3} />
          <span className="w-full font-semibold">{t.item.kind}</span>
          {Object.values(t.item.kinds).map((kind, i) => <span key={kind} className={`rounded-full px-2 py-1 ${i === 0 ? 'bg-highlight text-on-highlight' : 'ring-1 ring-border'}`}>{kind}</span>)}
        </div>
        <div className={block}>
          <Mark n={4} />
          <span className="block font-semibold"><Levelled level="product" size={16}>{f.product}</Levelled></span>
          <span className="block font-mono text-xs text-text-muted"><Levelled level="label" size={14}>{f.label}</Levelled></span>
        </div>
        <div className={block}>
          <Mark n={5} />
          <span className="flex justify-between text-xs"><span className="font-semibold">{t.item.price}</span><span>{f.price}</span></span>
          <svg viewBox="0 0 240 54" className="mt-2 w-full" fill="none" stroke="var(--color-primary)" strokeWidth="2.5" strokeLinejoin="round">
            <path d="M0 53H240" stroke="var(--color-border)" strokeWidth="1" />
            <path d="M6 44H60V36H112V38H160V22H206V12H234" />
          </svg>
        </div>
      </div>
      <Legend parts={t.guide.habits.parts} />
    </figure>
  )
}
