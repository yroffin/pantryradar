import { useEffect, useRef, useState, type ReactNode } from 'react'
import { movedName, takenName, type Aisle, type StockProposal, type WaitingFamily } from '../api/client'
import { department, t } from '../i18n'
import { Button, fieldClass } from '../ui/kit'
import { Levelled } from '../ui/Level'
import { aislesToChoose, chosenOf, groupsOf, type Choices } from './stocking'

interface StockProps {
  proposal: StockProposal
  aisles: Aisle[]
  choices: Choices
  busy: boolean
  /** Why the last try was refused. */
  error: unknown
  onChange: (choices: Choices) => void
  onAccept: () => void
}

/** The proposal beside the map: what to check, then every aisle that would receive something. */
export function Stock({ proposal, aisles, choices, busy, error, onChange, onAccept }: StockProps) {
  const title = useRef<HTMLHeadingElement>(null)
  useEffect(() => title.current?.focus(), [])
  const options = aislesToChoose(proposal, aisles)
  const groups = groupsOf(proposal, aisles, choices)
  const chosen = chosenOf(groups, choices)
  const count = chosen.reduce((n, a) => n + a.itemIds.length, 0)
  const toCheck = groups.flatMap(({ aisle, families }) => families.filter((f) => f.otherAisle !== '').map((family) => ({ aisle, family })))

  const tick = (families: WaitingFamily[], on: boolean) => {
    const left = new Set(choices.left)
    for (const f of families) {
      if (on) left.delete(f.itemId)
      else left.add(f.itemId)
    }
    onChange({ ...choices, left })
  }
  const row = (family: WaitingFamily, aisle: Aisle) => (
    <li key={family.itemId} className="flex flex-col gap-1 py-1">
      <label className="flex min-h-9 cursor-pointer items-center gap-2">
        <input type="checkbox" className="size-5 shrink-0 accent-primary" checked={!choices.left.has(family.itemId)} disabled={busy} onChange={(e) => tick([family], e.target.checked)} />
        <span className="min-w-0 break-words">{family.name}</span>
      </label>
      {family.otherAisle !== '' && <p className="font-semibold break-words text-alert">{t.stock.otherAisle(family.otherAisle)}</p>}
      <select
        aria-label={t.stock.aisleOf(family.name)} value={aisle.name} disabled={busy} className={`${fieldClass} font-normal lg:text-sm`}
        onChange={(e) => onChange({ ...choices, aisles: { ...choices.aisles, [family.itemId]: e.target.value } })}
      >
        {options.map((a) => <option key={a.name} value={a.name}>{department(a.name)}</option>)}
      </select>
    </li>
  )

  return (
    <div className="flex flex-col gap-4">
      <div>
        <h2 ref={title} tabIndex={-1} className="outline-none">{t.stock.title(count, chosen.length)}</h2>
        <p className="mt-1 text-text-muted">{t.stock.text}</p>
      </div>
      {toCheck.length > 0 && (
        <Unfolding open name={<b>{t.stock.toCheck}</b>} count={toCheck.length}>
          {toCheck.map(({ family, aisle }) => row(family, aisle))}
        </Unfolding>
      )}
      <ul className="flex flex-col">
        {groups.map(({ aisle, families }) => {
          const ticked = families.filter((f) => !choices.left.has(f.itemId)).length
          return (
            <li key={aisle.name} className="flex items-start gap-2 border-t border-border py-1">
              <span className="grid h-11 place-items-center">
                <input
                  type="checkbox" className="size-5 accent-primary" aria-label={t.stock.wholeAisle(department(aisle.name))} disabled={busy}
                  checked={ticked === families.length} ref={(box) => { if (box) box.indeterminate = ticked > 0 && ticked < families.length }}
                  onChange={(e) => tick(families, e.target.checked)}
                />
              </span>
              <Unfolding name={<Levelled level="aisle" unsaid>{department(aisle.name)}</Levelled>} count={ticked} fresh={aisle.id === ''}>
                {families.map((f) => row(f, aisle))}
              </Unfolding>
            </li>
          )
        })}
      </ul>
      {proposal.unknown.length > 0 && (
        <Unfolding name={<b>{t.stock.unknown}</b>} count={proposal.unknown.length}>
          {proposal.unknown.map((f) => <li key={f.itemId} className="py-1 break-words text-text-muted">{f.name}</li>)}
        </Unfolding>
      )}
      <div className="sticky -bottom-5 -mx-5 -mb-5 flex flex-col gap-2 border-t border-border bg-surface px-5 py-4">
        <p role="alert" className="font-semibold break-words text-alert empty:hidden">{error ? refusal(error) : ''}</p>
        <Button disabled={busy || count === 0} onClick={onAccept}>{t.stock.accept(count)}</Button>
      </div>
    </div>
  )
}

function refusal(error: unknown): string {
  const [moved, taken] = [movedName(error), takenName(error)]
  return moved !== null ? t.stock.moved(moved) : taken !== null ? t.stock.taken(taken) : t.actionFailed
}

function Unfolding({ name, count, fresh = false, open: first = false, children }: { name: ReactNode; count: number; fresh?: boolean; open?: boolean; children: ReactNode }) {
  const [open, setOpen] = useState(first)
  return (
    <div className="min-w-0 flex-1">
      <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex min-h-11 w-full items-center gap-2 text-left">
        <span className="min-w-0 break-words">{name}</span>
        <span className="text-text-muted">{count}</span>
        {fresh && <span className="ml-auto shrink-0 rounded-full bg-highlight px-2 text-on-highlight">{t.stock.fresh}</span>}
        <span aria-hidden="true" className={`shrink-0 text-text-muted ${fresh ? '' : 'ml-auto'}`}>{open ? '▾' : '▸'}</span>
      </button>
      {open && <ul>{children}</ul>}
    </div>
  )
}
