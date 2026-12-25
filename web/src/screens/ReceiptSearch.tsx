import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router'
import { api, type FoundLabel, type FoundPlace } from '../api/client'
import { dayWithYear, money, t } from '../i18n'
import { Levelled } from '../ui/Level'
import { columnsClass, Failure, fieldClass, Icon, Loading } from '../ui/kit'

/** The server refuses less than two letters or digits. */
export const searchable = (words: string) => (words.match(/[\p{L}\p{N}]/gu) ?? []).length >= 2

/** What the results add up to. */
export const summary = (places: FoundPlace[]) => ({
  count: places.reduce((sum, p) => sum + p.count, 0),
  cents: places.reduce((sum, p) => sum + p.cents, 0),
  jars: places.filter((p) => p.place === 'jar').length,
})

/**
 * The words are copied to the address: the results are there when coming back from one of them.
 * The field does not read them from it, as the router updates it too late for someone typing.
 */
export function useSearchWords(): [string, (words: string) => void] {
  const [params, setParams] = useSearchParams()
  const [words, setWords] = useState(params.get('q') ?? '')
  return [words, (typed) => {
    setWords(typed)
    setParams(typed ? { q: typed } : {}, { replace: true })
  }]
}

export function SearchField({ words, onChange }: { words: string; onChange: (words: string) => void }) {
  return (
    <label className="flex flex-col gap-1 lg:w-96 lg:shrink-0">
      {t.receipts.search}
      <input type="search" autoComplete="off" className={fieldClass} placeholder={t.receipts.searchHint} value={words} onChange={(e) => onChange(e.target.value)} />
    </label>
  )
}

/** The value once it has not changed for a while. */
function useSettled(value: string, ms = 250): string {
  const [settled, setSettled] = useState(value)
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), ms)
    return () => clearTimeout(timer)
  }, [value, ms])
  return settled
}

export function FoundPurchases({ words }: { words: string }) {
  const asked = useSettled(words.trim())
  const found = useQuery({
    queryKey: ['receipts', 'search', asked],
    queryFn: () => api.searchReceipts(asked),
    enabled: searchable(asked),
    placeholderData: keepPreviousData,
  })
  if (found.isPending) return <Loading />
  if (found.isError) return <Failure retry={() => void found.refetch()} />
  const { count, cents, jars } = summary(found.data)
  return (
    <>
      <p role="status" className="font-semibold">
        {found.data.length > 0 ? t.receipts.found(count, cents, jars) : t.receipts.foundNothing(asked)}
      </p>
      <div className={`contents lg:items-start lg:gap-y-6 ${columnsClass}`}>
        {found.data.map((p) => <Place key={p.place + p.itemId} place={p} />)}
      </div>
    </>
  )
}

function Place({ place: p }: { place: FoundPlace }) {
  return (
    <section>
      <h2>
        {p.place === 'jar' ? (
          <Link to={`/habitudes/${encodeURIComponent(p.itemId)}`} className="flex min-h-11 items-center gap-3">
            <span className="min-w-0 flex-1 break-words"><Levelled level="family" size={20} unsaid>{p.item}</Levelled></span>
            <Icon name="next" size={20} />
          </Link>
        ) : <Levelled level="label" size={20} unsaid>{t.receipts.places[p.place]}</Levelled>}
      </h2>
      <p className="text-text-muted">{t.receipts.foundIn(p.count, p.cents)}</p>
      <ul>
        {p.labels.map((l) => <li key={l.label} className="border-b border-border py-2"><Label label={l} toSort={p.place === 'unsorted'} /></li>)}
      </ul>
    </section>
  )
}

function Label({ label: l, toSort }: { label: FoundLabel; toSort: boolean }) {
  return (
    <>
      <details>
        <summary className="min-h-11 cursor-pointer py-1">
          <span className="font-semibold break-words">{l.product || l.label}</span>
          {l.product && <span className="block text-sm break-words text-text-muted">{l.label}</span>}
          <span className="block text-sm text-text-muted">{t.receipts.foundIn(l.count, l.cents)}</span>
        </summary>
        <ul className="pl-4">
          {l.purchases.map((b, i) => (
            <li key={i}>
              <Link to={`/administration/tickets/${encodeURIComponent(b.number)}`} className="flex min-h-13 items-center gap-3 py-1">
                <span className="flex-1">
                  <span className="block">{dayWithYear(b.purchasedAt)}</span>
                  <span className="block text-sm text-text-muted">
                    {t.receipts.shop(b)}, {t.receipts.quantity(b)}
                    {b.invalidated && <span className="font-semibold text-alert">, {t.receipts.invalidated}</span>}
                  </span>
                </span>
                <span className={`tabular-nums ${b.invalidated ? 'text-text-muted line-through' : ''}`}>{money(b.cents)}</span>
                <Icon name="next" size={18} />
              </Link>
            </li>
          ))}
        </ul>
      </details>
      {toSort && l.count > 0 && (
        <Link to={`/ranger?libelle=${encodeURIComponent(l.label)}`} className="inline-flex min-h-11 items-center font-semibold text-primary underline decoration-border decoration-2 underline-offset-4">
          {t.receipts.sortLabel}
        </Link>
      )}
    </>
  )
}
