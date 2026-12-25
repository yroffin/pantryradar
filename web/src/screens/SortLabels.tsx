import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useId, useRef, useState, type SyntheticEvent } from 'react'
import { useSearchParams } from 'react-router'
import { api, type LabelUse, refusalOf } from '../api/client'
import { t } from '../i18n'
import { Levelled, type Level } from '../ui/Level'
import { BackLink, Button, ButtonLink, columnsClass, Failure, fieldClass, Loading, Problem, Screen } from '../ui/kit'
import { currentLabel, type Draft, fold, type Names, namesOf, nextBatch, stillWaiting } from './names'

const shownSimilar = 6

/** What the last tap did, to undo it. */
interface Done {
  labels: string[]
  ignored: boolean
  from: 'batch' | 'single'
}

type Change = (next: Partial<Draft>) => void

const complete = (names: Names) => names.product.trim() !== '' && names.family.trim() !== ''

const toggled = (set: ReadonlySet<string>, name: string) => {
  const next = new Set(set)
  if (!next.delete(name)) next.add(name)
  return next
}

export function SortLabels() {
  const [params, setParams] = useSearchParams()
  const client = useQueryClient()
  const title = useRef<HTMLHeadingElement>(null)
  const labels = useQuery({ queryKey: ['labels'], queryFn: api.labels })
  const items = useQuery({ queryKey: ['items'], queryFn: api.items })
  const products = useQuery({ queryKey: ['products'], queryFn: api.products })
  // All of this lasts until the screen is left, whatever the refreshes.
  const [drafts, setDrafts] = useState<Record<string, Draft>>({})
  const [batch, setBatch] = useState<string[]>([])
  const [unticked, setUnticked] = useState<ReadonlySet<string>>(new Set())
  const [aside, setAside] = useState<ReadonlySet<string>>(new Set())
  const [oneByOne, setOneByOne] = useState(false)
  const [done, setDone] = useState<Done | null>(null)

  const ask = (label: string | null) => setParams(label === null ? {} : { libelle: label }, { replace: true })
  // A successful write refreshes the data first, then calls onSuccess.
  const sort = useMutation({
    mutationFn: ({ label, as }: { label: string; as: Names | null; from: Done['from'] }) =>
      as === null ? api.ignore(label) : api.assign(label, as.product, as.family),
    onSuccess: (_, { label, as, from }) => {
      setDone({ labels: [label], ignored: as === null, from })
      if (from === 'single') ask(null)
    },
  })
  const sortAll = useMutation({
    mutationFn: ({ rows }: { rows: { label: string; names: Names }[]; left: string[] }) =>
      api.assignAll(rows.map(({ label, names }) => ({ label, product: names.product, family: names.family }))),
    onSuccess: (_, { rows, left }) => {
      setDone({ labels: rows.map((r) => r.label), ignored: false, from: 'batch' })
      setAside((before) => new Set([...before, ...left]))
      setBatch([])
      window.scrollTo(0, 0)
    },
    // Someone else may have sorted a label: its row leaves.
    onError: () => client.invalidateQueries(),
  })
  const undo = useMutation({
    mutationFn: (last: Done) => api.forget(last.labels),
    onSuccess: (_, last) => {
      setDone(null)
      if (last.from === 'single') ask(last.labels[0] ?? null)
      else setBatch((now) => [...last.labels, ...now.filter((l) => !last.labels.includes(l))])
      title.current?.focus()
    },
  })

  if (labels.isPending || products.isPending) return <Loading />
  if (labels.isError || products.isError) {
    return <Screen><BackLink to="/" /><Failure retry={() => { void labels.refetch(); void products.refetch() }} /></Screen>
  }

  const busy = sort.isPending || sortAll.isPending || undo.isPending
  const forgetErrors = () => { sort.reset(); sortAll.reset(); undo.reset() }
  const asked = labels.data.find((l) => l.label === params.get('libelle'))
  let waiting = stillWaiting(batch, labels.data)
  const next = nextBatch(labels.data, aside)
  if (waiting.length === 0 && next.length > 0) {
    setBatch(next)
    waiting = stillWaiting(next, labels.data)
  }
  const inBatch = !asked && !oneByOne && waiting.length > 0
  const current = inBatch ? undefined : (asked ?? currentLabel(labels.data, null))
  const namesFor = (l: LabelUse) => namesOf(l, drafts[l.label] ?? { label: '' }, products.data)
  const changeOf = (label: string): Change => (change) => setDrafts((all) => ({ ...all, [label]: { ...all[label], ...change, label } }))

  const rows = waiting.map((l) => ({ use: l, label: l.label, names: namesFor(l) }))
  const ticked = rows.filter((r) => !unticked.has(r.label))
  const names = current && namesFor(current)
  const families = new Set(items.data?.map((i) => fold(i.name)))
  const refused = refusalOf(sortAll.error)

  const submit = (event: SyntheticEvent) => {
    event.preventDefault()
    if (!current || !names || !complete(names) || busy) return
    forgetErrors()
    sort.mutate({ label: current.label, as: names, from: 'single' })
  }
  const ignore = (label: string, from: Done['from']) => {
    forgetErrors()
    sort.mutate({ label, as: null, from })
  }
  const submitBatch = () => {
    forgetErrors()
    sortAll.mutate({ rows: ticked, left: rows.filter((r) => unticked.has(r.label)).map((r) => r.label) })
  }

  return (
    <Screen wide={inBatch}>
      <BackLink to="/" />
      <div>
        <h1 ref={title} tabIndex={-1} className="outline-none">{inBatch || current ? t.sort.title : t.sort.done}</h1>
        {(inBatch || current) && <p className="mt-2 text-text-muted">{inBatch ? t.sort.batchText : t.sort.text}</p>}
      </div>
      <datalist id="families">{items.data?.map((i) => <option key={i.id} value={i.name} />)}</datalist>
      {inBatch && (
        <ul className="border-t border-border lg:grid lg:grid-cols-2 lg:gap-x-12">
          {rows.map((r) => (
            <Row
              key={r.label}
              use={r.use}
              names={r.names}
              newFamily={items.data !== undefined && !families.has(fold(r.names.family))}
              ticked={!unticked.has(r.label)}
              refused={refused?.label === r.label}
              busy={busy}
              onTick={() => setUnticked((set) => toggled(set, r.label))}
              onChange={changeOf(r.label)}
              onIgnore={() => ignore(r.label, 'batch')}
            />
          ))}
        </ul>
      )}
      {current && names && (
        <form id="sort" onSubmit={submit} className="flex flex-col gap-4">
          <div role="status" className="rounded-card bg-surface p-5 ring-1 ring-border ring-inset shadow-card">
            <p className="text-xl font-bold break-words"><Levelled level="label" size={20} unsaid>{current.label}</Levelled></p>
            <p className="mt-1 text-text-muted">{t.sort.seen(current.count, current.department)}</p>
            <p className="text-text-muted">{t.sort.seenAt(current.retailers)}</p>
          </div>
          <Fields names={names} onChange={changeOf(current.label)} />
        </form>
      )}
      <div key="bar" className="sticky top-(--header) bottom-0 z-10 -mx-5 flex flex-col gap-2 bg-background px-5 pt-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))]">
        <div className="flex items-center justify-between gap-3 empty:hidden lg:justify-start">
          <p role="status" className="font-semibold empty:hidden">{done && (done.ignored ? t.sort.setAside : t.sort.sorted(done.labels.length))}</p>
          {done && <Button tone="quiet" disabled={busy} onClick={() => { forgetErrors(); undo.mutate(done) }}>{t.sort.undo}</Button>}
        </div>
        <Problem show={sort.isError || undo.isError || (sortAll.isError && !refused)} />
        <p role="alert" className="font-semibold break-words text-alert empty:hidden">{refused && t.sort.refused(refused.label, refused.reason)}</p>
        {inBatch && <Button className="lg:min-w-80 lg:self-start" disabled={busy || ticked.length === 0 || !ticked.every((r) => complete(r.names))} onClick={submitBatch}>{t.sort.batch(ticked.length)}</Button>}
        {current && names && (
          <div className="grid grid-cols-2 gap-3">
            <Button tone="plain" disabled={busy} onClick={() => ignore(current.label, 'single')}>{t.sort.ignore}</Button>
            <Button type="submit" form="sort" disabled={busy || !complete(names)}>{t.sort.assign}</Button>
          </div>
        )}
      </div>
      {(inBatch || current) && (
        <div className="flex flex-wrap items-center justify-between gap-3 lg:justify-start">
          <p className="text-text-muted">{t.sort.left(labels.data.length)}</p>
          {inBatch && <Button tone="quiet" onClick={() => setOneByOne(true)}>{t.sort.oneByOne}</Button>}
          {current && waiting.length > 0 && <Button tone="quiet" onClick={() => { setOneByOne(false); ask(null) }}>{t.sort.byBatch}</Button>}
        </div>
      )}
      {!inBatch && !current && <ButtonLink to="/" className="self-start">{t.menu.pantry}</ButtonLink>}
      <Ignored inColumns={inBatch} onRedo={(label) => { setDone(null); ask(label) }} />
    </Screen>
  )
}

function Row({ use, names, newFamily, ticked, refused, busy, onTick, onChange, onIgnore }: {
  use: LabelUse
  names: Names
  newFamily: boolean
  ticked: boolean
  refused: boolean
  busy: boolean
  onTick: () => void
  onChange: Change
  onIgnore: () => void
}) {
  const [open, setOpen] = useState(false)
  return (
    <li className={`border-b border-border py-2 ${refused ? 'border-l-6 border-l-alert pl-2' : ''}`}>
      <div className="flex items-center gap-2">
        <label className="grid size-12 shrink-0 cursor-pointer place-items-center">
          <input type="checkbox" className="size-6 accent-primary" checked={ticked} onChange={onTick} aria-label={t.sort.tick(names.product)} />
        </label>
        <button type="button" aria-expanded={open} title={t.sort.edit(use.label)} onClick={() => setOpen(!open)} className="min-h-12 min-w-0 flex-1 text-left">
          <span className="block text-sm break-words text-text-muted"><Levelled level="label" size={14} unsaid>{use.label}</Levelled></span>
          <span className="block text-sm text-text-muted">{t.sort.seenAt(use.retailers)}</span>
          <Proposal level="product" title={t.sort.product} value={names.product} fresh={names.known ? '' : t.sort.newProduct} dim={!ticked} />
          <Proposal level="family" title={t.sort.family} value={names.family} fresh={!names.known && newFamily ? t.sort.newFamily : ''} dim={!ticked} />
          {!open && names.toCheck.length > 0 && <span className="mt-1 block text-sm font-semibold break-words text-alert">{t.sort.toCheck(names.toCheck)}</span>}
          {!open && names.familyToCheck && <span className="mt-1 block text-sm font-semibold break-words text-alert">{t.sort.familyToCheck}</span>}
        </button>
      </div>
      {open && (
        <div className="flex flex-col gap-4 py-3">
          <Fields names={names} onChange={onChange} />
          <Button tone="plain" className="self-start" disabled={busy} onClick={onIgnore}>{t.sort.ignore}</Button>
        </div>
      )}
    </li>
  )
}

/** A name suggested, next to what it is, and whether it would be created. */
function Proposal({ level, title, value, fresh, dim }: { level: Level; title: string; value: string; fresh: string; dim: boolean }) {
  return (
    <span className="mt-1 flex items-baseline gap-2">
      <span className="w-20 shrink-0 text-sm text-text-muted"><Levelled level={level} size={14}>{title} </Levelled></span>
      <span className={`min-w-0 font-semibold break-words ${dim ? 'text-text-muted' : ''}`}>{value} </span>
      {fresh && <span className="shrink-0 rounded-full bg-highlight text-on-highlight px-2 text-sm">{fresh}</span>}
    </span>
  )
}

/** The two names of a label, and the products they may join. */
function Fields({ names, onChange }: { names: Names; onChange: Change }) {
  const hint = useId()
  const familyHint = useId()
  return (
    <>
      <label className="flex flex-col gap-1">
        <Levelled level="product">{t.sort.product}</Levelled>
        <input className={fieldClass} value={names.product} maxLength={60} onChange={(e) => onChange({ product: e.target.value })} placeholder={t.sort.productPlaceholder} aria-describedby={hint} enterKeyHint="done" autoComplete="off" autoCapitalize="none" />
      </label>
      <div id={hint} className="-mt-2 flex flex-col gap-1 empty:hidden">
        {names.toCheck.length > 0 && <p className="font-semibold text-alert">{t.sort.toCheck(names.toCheck)}</p>}
        {names.product.trim() !== '' && <p className="text-text-muted">{names.known ? t.sort.joins : t.sort.creates}</p>}
      </div>
      <label className="flex flex-col gap-1">
        <Levelled level="family">{t.sort.family}</Levelled>
        <input className={`${fieldClass} read-only:bg-muted`} value={names.family} readOnly={names.known} maxLength={60} onChange={(e) => onChange({ family: e.target.value })} placeholder={t.sort.familyPlaceholder} list="families" aria-describedby={familyHint} enterKeyHint="done" autoComplete="off" autoCapitalize="none" />
      </label>
      <p id={familyHint} className="-mt-2 font-semibold text-alert empty:hidden">{names.familyToCheck && t.sort.familyToCheck}</p>
      {names.similar.length > 0 && (
        <section className="flex flex-col gap-2">
          <h2 className="text-lg">{t.sort.similar}</h2>
          <div className="flex flex-wrap gap-2">
            {names.similar.slice(0, shownSimilar).map((p) => (
              <button key={p.product} type="button" className="min-h-11 rounded-full bg-highlight text-on-highlight px-4 text-left font-semibold break-words" onClick={() => onChange({ product: p.product, family: p.family })}>{p.product}</button>
            ))}
          </div>
          {names.similar.length > shownSimilar && <p className="text-text-muted">{t.sort.more(names.similar.length - shownSimilar)}</p>}
        </section>
      )}
    </>
  )
}

function Ignored({ inColumns, onRedo }: { inColumns: boolean; onRedo: (label: string) => void }) {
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
      <h2><Levelled level="label" size={20}>{t.sort.ignored}</Levelled></h2>
      <ul className={`mt-1 ${inColumns ? columnsClass : ''}`}>
        {ignored.data.map((label) => (
          <li key={label} className="flex items-center justify-between gap-3 border-b border-border">
            <span className="min-w-0 break-words text-text-muted">{label}</span>
            <Button tone="quiet" className="shrink-0" disabled={redo.isPending} aria-label={t.sort.redoLabel(label)} onClick={() => redo.mutate(label)}>{t.sort.redo}</Button>
          </li>
        ))}
      </ul>
      <Problem show={redo.isError} />
    </section>
  )
}
