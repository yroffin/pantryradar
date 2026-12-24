import { useMutation, useQuery } from '@tanstack/react-query'
import { useState, type SyntheticEvent } from 'react'
import { useSearchParams } from 'react-router'
import { api } from '../api/client'
import { t } from '../i18n'
import { BackLink, Button, ButtonLink, Failure, fieldClass, Loading, Problem, Screen } from '../ui/kit'
import { currentLabel, type Draft, namesOf } from './names'

const shownSimilar = 6

export function SortLabels() {
  const [params, setParams] = useSearchParams()
  const labels = useQuery({ queryKey: ['labels'], queryFn: api.labels })
  const items = useQuery({ queryKey: ['items'], queryFn: api.items })
  const products = useQuery({ queryKey: ['products'], queryFn: api.products })
  const [draft, setDraft] = useState<Draft>({ label: '' })
  const sort = useMutation({
    mutationFn: ({ label, as }: { label: string; as: { product: string; family: string } | null }) =>
      as === null ? api.ignore(label) : api.assign(label, as.product, as.family),
  })
  if (labels.isPending || products.isPending) return <Loading />
  if (labels.isError || products.isError) {
    return <Screen><BackLink to="/" /><Failure retry={() => { void labels.refetch(); void products.refetch() }} /></Screen>
  }
  const ignored = <Ignored onRedo={(label) => setParams({ libelle: label }, { replace: true })} />
  const current = currentLabel(labels.data, params.get('libelle'))
  if (!current) {
    return (
      <Screen>
        <BackLink to="/" />
        <h1>{t.sort.done}</h1>
        <ButtonLink to="/" className="self-start">{t.tabs.pantry}</ButtonLink>
        {ignored}
      </Screen>
    )
  }
  const names = namesOf(current, draft, products.data)
  const ready = names.product.trim() !== '' && names.family.trim() !== ''
  const change = (next: Partial<Draft>) => setDraft({ ...(draft.label === current.label ? draft : {}), ...next, label: current.label })
  const submit = (event: SyntheticEvent) => {
    event.preventDefault()
    if (ready && !sort.isPending) sort.mutate({ label: current.label, as: { product: names.product, family: names.family } })
  }
  return (
    <Screen>
      <BackLink to="/" />
      <div>
        <h1>{t.sort.title}</h1>
        <p className="mt-2 text-slate">{t.sort.text}</p>
      </div>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <div role="status" className="rounded-3xl bg-porcelain p-5 ring-3 ring-cobalt ring-inset">
          <p className="text-xl font-bold break-words">{current.label}</p>
          <p className="mt-1 text-slate">{t.sort.seen(current.count, current.department)}</p>
        </div>
        <label className="flex flex-col gap-1">
          {t.sort.product}
          <input className={fieldClass} value={names.product} maxLength={60} onChange={(e) => change({ product: e.target.value })} placeholder={t.sort.productPlaceholder} aria-describedby="sort-hint" enterKeyHint="done" autoComplete="off" autoCapitalize="none" />
        </label>
        <div id="sort-hint" className="-mt-2 flex flex-col gap-1 empty:hidden">
          {names.toCheck.length > 0 && <p className="font-semibold text-tomato">{t.sort.toCheck(names.toCheck)}</p>}
          {names.product.trim() !== '' && <p className="text-slate">{names.known ? t.sort.joins : t.sort.creates}</p>}
        </div>
        <label className="flex flex-col gap-1">
          {t.sort.family}
          <input className={`${fieldClass} read-only:bg-mist`} value={names.family} readOnly={names.known} maxLength={60} onChange={(e) => change({ family: e.target.value })} placeholder={t.sort.familyPlaceholder} list="families" enterKeyHint="done" autoComplete="off" autoCapitalize="none" />
        </label>
        <datalist id="families">{items.data?.map((i) => <option key={i.id} value={i.name} />)}</datalist>
        {names.similar.length > 0 && (
          <section className="flex flex-col gap-2">
            <h2 className="text-lg">{t.sort.similar}</h2>
            <div className="flex flex-wrap gap-2">
              {names.similar.slice(0, shownSimilar).map((p) => (
                <button key={p.product} type="button" className="min-h-11 rounded-full bg-butter px-4 text-left font-semibold break-words" onClick={() => change({ product: p.product, family: p.family })}>{p.product}</button>
              ))}
            </div>
            {names.similar.length > shownSimilar && <p className="text-slate">{t.sort.more(names.similar.length - shownSimilar)}</p>}
          </section>
        )}
        <Problem show={sort.isError} />
        <div className="grid grid-cols-2 gap-3">
          <Button tone="plain" disabled={sort.isPending} onClick={() => sort.mutate({ label: current.label, as: null })}>{t.sort.ignore}</Button>
          <Button type="submit" disabled={sort.isPending || !ready}>{t.sort.assign}</Button>
        </div>
      </form>
      <p className="text-slate">{t.sort.left(labels.data.length)}</p>
      {ignored}
    </Screen>
  )
}

function Ignored({ onRedo }: { onRedo: (label: string) => void }) {
  const ignored = useQuery({ queryKey: ['ignored'], queryFn: api.ignoredLabels })
  const redo = useMutation({
    mutationFn: async (label: string) => {
      await api.forget([label])
      onRedo(label)
    },
  })
  if (!ignored.data?.length) return null
  return (
    <section>
      <h2>{t.sort.ignored}</h2>
      <ul className="mt-1">
        {ignored.data.map((label) => (
          <li key={label} className="flex items-center justify-between gap-3 border-b border-mist">
            <span className="min-w-0 break-words text-slate">{label}</span>
            <Button tone="quiet" className="shrink-0" disabled={redo.isPending} aria-label={t.sort.redoLabel(label)} onClick={() => redo.mutate(label)}>{t.sort.redo}</Button>
          </li>
        ))}
      </ul>
      <Problem show={redo.isError} />
    </section>
  )
}
