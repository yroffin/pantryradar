import type { ReactNode } from 'react'
import { Link } from 'react-router'
import type { PlaceSpend } from '../api/client'
import { about, department, t } from '../i18n'
import { Icon } from '../ui/kit'
import { Levelled, type Level } from '../ui/Level'

const maxPlaces = 5

const sum = (places: PlaceSpend[]) => places.reduce((total, p) => total + p.cents, 0)

/** Where the money goes: the largest places, then the others in one line. */
export function Spending({ cents, places }: { cents: number; places: PlaceSpend[] }) {
  const most = Math.max(places[0]?.cents ?? 0, 1)
  const others = places.slice(maxPlaces)
  return (
    <section className="flex flex-col gap-2">
      <h2>{t.habits.spending}</h2>
      <p className="text-text-muted">{t.habits.total(cents)}</p>
      <ul>
        {places.slice(0, maxPlaces).map((p) => <Place key={p.name} place={p} most={most} />)}
        {others.length > 0 && (
          <Fold level="aisle" name={t.habits.otherPlaces(others.length)} cents={sum(others)}>
            {others.map((p) => <Place key={p.name} place={p} most={most} />)}
          </Fold>
        )}
      </ul>
    </section>
  )
}

function Place({ place: p, most }: { place: PlaceSpend; most: number }) {
  const share = Math.min(100, Math.max(0, (p.cents / most) * 100))
  return (
    <Fold level={p.name === '' ? undefined : 'aisle'} unsaid name={department(p.name)} cents={p.cents} bar={<span className="mt-1 block h-3 rounded-full bg-muted"><span className="block h-full rounded-full bg-highlight" style={{ width: `${share}%` }} /></span>}>
      {p.families.map((f) => <Part key={f.itemId} to={`/habitudes/${encodeURIComponent(f.itemId)}`} level="family" unsaid name={f.name} cents={f.cents} />)}
      {p.unsortedCents !== 0 && <Part to="/ranger" level="label" name={t.habits.unsorted} cents={p.unsortedCents} />}
      {p.ignoredCents !== 0 && <Part level="label" name={t.habits.ignored} cents={p.ignoredCents} />}
    </Fold>
  )
}

/** The browser unfolds it, by touch or with the keyboard. */
function Fold({ level, unsaid = false, name, cents, bar, children }: { level: Level | undefined; unsaid?: boolean; name: string; cents: number; bar?: ReactNode; children: ReactNode }) {
  return (
    <li>
      <details>
        <summary className="min-h-11 cursor-pointer list-none py-2 [&::-webkit-details-marker]:hidden [details[open]>&_.fold]:rotate-180">
          <span className="flex items-center gap-2">
            <span className="min-w-0 flex-1 break-words">{level ? <Levelled level={level} unsaid={unsaid}>{name}</Levelled> : name}</span>
            <span className="font-semibold tabular-nums">{about(cents)}</span>
            <span className="fold"><Icon name="down" size={18} /></span>
          </span>
          {bar}
        </summary>
        <ul className="pb-2 pl-4">{children}</ul>
      </details>
    </li>
  )
}

function Part({ to, level, unsaid = false, name, cents }: { to?: string; level: Level; unsaid?: boolean; name: string; cents: number }) {
  const row = 'flex min-h-11 items-center gap-2 border-b border-border'
  const text = (
    <>
      <span className="min-w-0 flex-1 break-words"><Levelled level={level} size={16} unsaid={unsaid}>{name}</Levelled></span>
      <span className="tabular-nums">{about(cents)}</span>
    </>
  )
  return (
    <li>
      {to ? <Link to={to} className={row}>{text}<Icon name="next" size={18} /></Link> : <span className={`${row} pr-6.5 text-text-muted`}>{text}</span>}
    </li>
  )
}
