import { useMutation, useQuery } from '@tanstack/react-query'
import { ClientResponseError } from 'pocketbase'
import { useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { api, type Uploaded } from '../api/client'
import { choose, chosenFiles, newBatch } from '../api/uploads'
import { dayWithYear, money, t } from '../i18n'
import { DropZone, PickButton } from '../ui/FilePicker'
import { BackLink, Button, ButtonLink, cardClass, Failure, Icon, Loading, Problem, Screen } from '../ui/kit'
import { ShopMark, WayIn } from '../ui/Shop'
import { detailsOf, whyOf } from './unread'

/** Files, in two steps (ADR 0027): what was read, then what to load. Nothing is written before "Charger". */
export function Upload() {
  const [batch, setBatch] = useState(chosenFiles)
  const [step, setStep] = useState<1 | 2>(1)
  // By position in the batch. Everything ready is loaded unless someone says otherwise.
  const [left, setLeft] = useState<ReadonlySet<number>>(new Set())
  const load = useMutation({ mutationFn: api.load, onSuccess: () => choose([]) })
  const analysis = useQuery({
    queryKey: ['uploads', batch.id], queryFn: () => api.analyse(batch.files),
    // Once loaded, every screen is refreshed: these files are not to be sent again.
    enabled: batch.files.length > 0 && !load.isPending && !load.data, staleTime: Infinity, gcTime: 0, retry: false,
  })
  const start = (files: File[]) => {
    load.reset()
    setBatch(newBatch(files))
    setLeft(new Set())
    setStep(1)
  }

  if (load.data) return <Loaded results={load.data} again={() => start([])} />
  if (batch.files.length === 0) {
    return (
      <Screen>
        <BackLink to="/administration" />
        <div className="flex flex-col gap-3"><h1>{t.uploads.title}</h1><p className="text-text-muted">{t.uploads.text}</p></div>
        <DropZone onPick={start} />
      </Screen>
    )
  }
  if (analysis.isPending) return <Loading />
  if (analysis.isError) return <Screen><BackLink to="/administration" /><Failure retry={() => void analysis.refetch()} /></Screen>
  if (step === 1) {
    return <Analysis files={batch.files} results={analysis.data} onAdd={(more) => start([...batch.files, ...more])} onNext={() => setStep(2)} />
  }
  return (
    <Validation
      results={analysis.data} left={left} busy={load.isPending} error={load.error}
      onTick={(i) => setLeft((before) => { const after = new Set(before); if (!after.delete(i)) after.add(i); return after })}
      onBack={() => setStep(1)}
      onLoad={() => load.mutate(batch.files.filter((_, i) => analysis.data[i]?.state === 'ready' && !left.has(i)))}
    />
  )
}

function Steps({ at }: { at: 1 | 2 }) {
  return (
    <ol className="flex items-center gap-3">
      {([1, 2] as const).map((n) => (
        <li key={n} className="flex items-center gap-2" aria-current={at === n ? 'step' : undefined}>
          {n === 2 && <span aria-hidden="true" className={`mr-1 h-0.5 w-8 ${at === 2 ? 'bg-primary' : 'bg-muted'}`} />}
          <span aria-hidden="true" className={`grid size-8 place-items-center rounded-full font-semibold ${at >= n ? 'bg-primary text-on-primary' : 'border-2 border-border text-text-muted'}`}>
            {at > n ? <Icon name="check" size={18} /> : n}
          </span>
          <span className={at === n ? 'font-bold' : 'text-text-muted'}>{t.uploads.steps[n]}</span>
        </li>
      ))}
    </ol>
  )
}

function Top({ at, title, text }: { at: 1 | 2; title: string; text: string }) {
  return (
    <>
      <BackLink to="/administration" />
      <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div className="flex flex-col gap-2"><h1>{title}</h1><p className="text-text-muted">{text}</p></div>
        <Steps at={at} />
      </div>
    </>
  )
}

export function State({ state }: { state: Uploaded['state'] }) {
  const good = state === 'ready' || state === 'loaded'
  return (
    <span className={`inline-flex shrink-0 items-center gap-1.5 font-semibold ${good ? 'text-primary' : state === 'known' ? 'text-text-muted' : 'text-alert'}`}>
      {state !== 'known' && <Icon name={good ? 'check' : 'close'} size={18} />}
      {t.uploads.states[state]}
    </span>
  )
}

/** Why a file cannot be loaded, in the words used for the mails. */
function Why({ reason }: { reason: string }) {
  return (
    <>
      <span className="block text-text-muted">{t.receipts.why[whyOf(reason)].title}.</span>
      {t.receipts.details(detailsOf(reason)).map((detail) => <span key={detail} className="block break-words text-text-muted">{detail}</span>)}
    </>
  )
}

export function Analysis({ files, results, onAdd, onNext }: { files: { name: string; size: number }[]; results: Uploaded[]; onAdd: (files: File[]) => void; onNext: () => void }) {
  const ready = results.filter((r) => r.state === 'ready').length
  return (
    <Screen wide>
      <Top at={1} title={t.uploads.ready(ready, results.length)} text={t.uploads.analysed} />
      <ul className="flex flex-col gap-3">
        {results.map((r, i) => (
          <li key={i} className={`${cardClass} flex flex-col gap-2 p-4 lg:flex-row lg:items-center lg:gap-5`}>
            <span className="flex min-w-0 items-center gap-3 lg:w-72 lg:shrink-0">
              <span className="text-text-muted"><Icon name="file" /></span>
              <span className="min-w-0">
                <span className="block font-semibold break-words">{files[i]?.name}</span>
                <span className="block text-sm text-text-muted">{t.uploads.size(files[i]?.size ?? 0)}</span>
              </span>
            </span>
            <span className="min-w-0 flex-1">
              {r.receipt.retailer && <span className="block font-semibold">{t.receipts.document(r.receipt)}</span>}
              {r.state === 'unknown' && <span className="block text-text-muted">{t.uploads.formats}</span>}
              {r.state === 'refused' && <Why reason={r.reason} />}
              {(r.state === 'ready' || r.state === 'known') && <span className="block break-words text-text-muted">{t.uploads.summary(r.receipt)}</span>}
            </span>
            <State state={r.state} />
          </li>
        ))}
      </ul>
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center">
        {ready > 0 && <Button className="lg:min-w-80" onClick={onNext}>{t.uploads.check(ready)}</Button>}
        <PickButton tone="plain" already={files.length} onPick={onAdd}>{t.uploads.add}</PickButton>
        <ButtonLink tone="quiet" to="/administration">{t.uploads.cancel}</ButtonLink>
      </div>
    </Screen>
  )
}

interface ValidationProps {
  results: Uploaded[]
  left: ReadonlySet<number>
  busy: boolean
  error: Error | null
  onTick: (position: number) => void
  onBack: () => void
  onLoad: () => void
}

export function Validation({ results, left, busy, error, onTick, onBack, onLoad }: ValidationProps) {
  const ready = results.map((file, position) => ({ file, position })).filter(({ file }) => file.state === 'ready')
  const [picked, setPicked] = useState(ready[0]?.position)
  const shown = ready.find((r) => r.position === picked) ?? ready[0]
  const ticked = ready.filter((r) => !left.has(r.position)).length
  const collecting = error instanceof ClientResponseError && error.status === 409
  return (
    <Screen wide>
      <Top at={2} title={t.uploads.validate} text={t.uploads.validateText} />
      <div className="flex flex-col gap-6 lg:grid lg:grid-cols-[22rem_minmax(0,1fr)] lg:items-start lg:gap-10">
        <ul className="flex flex-col gap-3">
          {ready.map(({ file: { receipt: r }, position }) => (
            <li key={position} className={`${cardClass} flex items-center gap-3 px-4 ${position === shown?.position ? 'ring-2! ring-primary!' : ''}`}>
              <input type="checkbox" className="size-6 shrink-0 accent-primary" checked={!left.has(position)} onChange={() => onTick(position)} aria-label={t.uploads.tick(r)} />
              <button type="button" aria-pressed={position === shown?.position} onClick={() => setPicked(position)} className="flex min-w-0 flex-1 items-center gap-3 py-4 text-left">
                <ShopMark from={r} />
                <span className="min-w-0 flex-1">
                  <span className="block font-semibold">{t.receipts.shop(r)}</span>
                  <span className="block text-sm text-text-muted">{dayWithYear(r.purchasedAt)}</span>
                </span>
                <span className="font-semibold tabular-nums">{money(r.totalCents)}</span>
              </button>
            </li>
          ))}
        </ul>
        {shown && <Detail file={shown.file} />}
      </div>
      <p role="alert" className="font-semibold text-alert empty:hidden">{collecting && t.uploads.busy}</p>
      <Problem show={error !== null && !collecting} />
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center">
        <Button className="lg:min-w-80" disabled={busy || ticked === 0} onClick={onLoad}>{busy ? t.uploads.loading : t.uploads.load(ticked)}</Button>
        <Button tone="plain" disabled={busy} onClick={onBack}>{t.uploads.backToAnalysis}</Button>
        {!busy && <ButtonLink tone="quiet" to="/administration">{t.uploads.cancel}</ButtonLink>}
      </div>
    </Screen>
  )
}

function Detail({ file: { receipt: r, lines, replaces, newLabels } }: { file: Uploaded }) {
  const invoice = r.retailer === 'fourgon'
  return (
    <section className={`${cardClass} flex min-w-0 flex-col gap-5 p-5`}>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0">
          <h2>{t.receipts.document(r)}</h2>
          <p className="break-words text-text-muted">{t.uploads.identity(r)}</p>
        </div>
        <WayIn way="upload" />
      </div>
      <div>
        <h3 className="mb-1 font-semibold">{t.uploads.lines(lines.length, invoice)}</h3>
        <ul>
          {lines.map((l, i) => (
            <li key={i} className="border-b border-border py-2.5">
              <span className="flex justify-between gap-4 font-semibold"><span className="min-w-0 break-words">{l.label}</span><span className="shrink-0 tabular-nums">{money(l.cents)}</span></span>
              <span className="block text-sm text-text-muted">{t.receipts.quantity(l)}</span>
            </li>
          ))}
        </ul>
      </div>
      {invoice && <p className="text-sm text-text-muted">{t.uploads.withVat}</p>}
      <p className="flex items-baseline justify-between text-xl font-extrabold"><span>{t.receipts.total}</span><span className="tabular-nums">{money(r.totalCents)}</span></p>
      <ul className="flex flex-col gap-1">
        <Checked>{invoice ? t.uploads.sumsWithVat : t.uploads.sums}</Checked>
        <Checked>{replaces ? t.uploads.replaces : t.uploads.neverLoaded}</Checked>
        <li className="text-text-muted">{t.uploads.newLabels(newLabels.length)}</li>
      </ul>
    </section>
  )
}

const Checked = ({ children }: { children: ReactNode }) => (
  <li className="flex items-center gap-1.5 font-semibold text-primary"><Icon name="check" size={18} />{children}</li>
)

/** What was written. The server read the files again: one may have become known, or unreadable, meanwhile. */
export function Loaded({ results, again }: { results: Uploaded[]; again: () => void }) {
  const loaded = results.filter((r) => r.state === 'loaded').map((r) => r.receipt).sort((a, b) => b.purchasedAt.localeCompare(a.purchasedAt))
  const others = results.filter((r) => r.state !== 'loaded')
  const toSort = new Set(results.filter((r) => r.state === 'loaded').flatMap((r) => r.newLabels)).size
  return (
    <Screen>
      <BackLink to="/administration" />
      <div className="flex flex-col gap-3">
        <h1 role="status">{t.uploads.done(loaded.length)}</h1>
        {loaded.length > 0 && <p className="text-lg text-text-muted">{t.uploads.doneText(loaded)}</p>}
      </div>
      {loaded.length > 0 && (
        <ul>
          {loaded.map((r) => (
            <li key={r.number} className="border-b border-border">
              <Link to={`/administration/tickets/${encodeURIComponent(r.number)}`} className="flex min-h-14 items-center justify-between gap-3 font-semibold">
                {t.receipts.shop(r)}, {dayWithYear(r.purchasedAt)}<Icon name="next" size={20} />
              </Link>
            </li>
          ))}
        </ul>
      )}
      {others.map((r, i) => (
        <p key={i} className="flex flex-col">
          <State state={r.state} />
          {r.state === 'known' ? <span className="text-text-muted">{t.receipts.document(r.receipt)}, {t.uploads.summary(r.receipt)}</span> : <Why reason={r.reason} />}
        </p>
      ))}
      {toSort > 0 && <p>{t.uploads.toSort(toSort)}</p>}
      <div className="flex flex-col gap-3">
        {toSort > 0 && <ButtonLink to="/ranger">{t.uploads.sort(toSort)}</ButtonLink>}
        <Button tone="plain" onClick={again}>{t.uploads.again}</Button>
      </div>
    </Screen>
  )
}
