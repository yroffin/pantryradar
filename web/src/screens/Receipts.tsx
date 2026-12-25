import { useMutation, useQuery } from '@tanstack/react-query'
import { ClientResponseError } from 'pocketbase'
import { useState, type ReactNode } from 'react'
import { Link, useNavigate, useParams, useSearchParams } from 'react-router'
import { api, type MailTrace, type PlacedReceipt, type Receipt, type ReceiptDetail, type ReceiptLine, type SourceKind } from '../api/client'
import { useScans } from '../api/scans'
import { dayWithYear, department, money, t } from '../i18n'
import { Levelled } from '../ui/Level'
import { BackLink, Button, ButtonLink, Column, Columns, columnsClass, Failure, fieldClass, Icon, Loading, Problem, Screen } from '../ui/kit'
import { Rail } from '../ui/Rail'
import { shopKey, ShopMark, shops, WayOf } from '../ui/Shop'
import { FoundPurchases, searchable, SearchField, useSearchWords } from './ReceiptSearch'
import { byReason, detailsOf } from './unread'

/** What each place cost, on the receipts that count, by name. */
export function spending(receipts: PlacedReceipt[]): { name: string; cents: number }[] {
  const totals = new Map<string, number>()
  for (const r of receipts) {
    for (const p of r.places) totals.set(p.name, (totals.get(p.name) ?? 0) + (r.invalidated ? 0 : p.cents))
  }
  return [...totals].map(([name, cents]) => ({ name, cents })).sort((a, b) => a.name.localeCompare(b.name, 'fr'))
}

export function Receipts() {
  const receipts = useQuery({ queryKey: ['receipts'], queryFn: api.receipts })
  const imports = useQuery({ queryKey: ['imports'], queryFn: api.imports })
  const [chosen, setChosen] = useState('')
  const [words, setWords] = useSearchWords()
  const [params] = useSearchParams()
  if (receipts.isPending || imports.isPending) return <Loading />
  if (receipts.isError || imports.isError) {
    return <Screen wide><BackLink to="/administration" /><Failure retry={() => { void receipts.refetch(); void imports.refetch() }} /></Screen>
  }
  // Only one shop, when Administration leads here for it.
  const shop = shops.find((s) => shopKey(s) === params.get('enseigne'))
  const ofShop = (from: { retailer: Receipt['retailer']; banner: Receipt['banner'] }) => !shop || shopKey(from) === shopKey(shop)
  const all = receipts.data.filter(ofShop)
  const failed = imports.data.failed.filter(ofShop)
  const oldest = all.at(-1)
  const counting = all.filter((r) => !r.invalidated)
  const places = spending(all)
  // What has no place has an empty name, which is not a choice.
  const picked = chosen ? places.find((p) => p.name === chosen) : undefined
  return (
    <Screen wide>
      <BackLink to="/administration" />
      {oldest ? (
        <>
          <div className="contents lg:flex lg:items-end lg:justify-between lg:gap-12">
            <div className="flex flex-col gap-3">
              {shop && <p className="font-semibold">{t.receipts.shop(shop)}</p>}
              <h1>{t.receipts.title(all.length, counting.reduce((sum, r) => sum + r.totalCents, 0))}</h1>
              <p className="text-text-muted">
                {t.receipts.since(oldest.purchasedAt)} {t.receipts.setAside(all.length - counting.length)}
              </p>
            </div>
            {shop ? <ButtonLink tone="plain" to="/administration/tickets" className="self-start">{t.receipts.everyShop}</ButtonLink> : <SearchField words={words} onChange={setWords} />}
          </div>
          {searchable(words) ? <FoundPurchases words={words} /> : (
            <>
              <section className="flex flex-col gap-4" aria-label={t.receipts.rail}>
                <Rail receipts={all} place={picked?.name ?? ''} />
                <label className="flex flex-col gap-1 lg:w-96">
                  <Levelled level="aisle">{t.receipts.highlight}</Levelled>
                  <select className={fieldClass} value={picked?.name ?? ''} onChange={(e) => setChosen(e.target.value)}>
                    <option value="">{t.receipts.noDepartment}</option>
                    {places.filter((p) => p.name).map((p) => <option key={p.name} value={p.name}>{department(p.name)}</option>)}
                  </select>
                </label>
                <p role="status" className="empty:hidden">
                  {picked && (
                    <>
                      <span aria-hidden="true" className="mr-2 inline-block size-3 bg-highlight ring-1 ring-primary" />
                      {t.receipts.spent(picked.name, picked.cents)}
                    </>
                  )}
                </p>
              </section>
              <section>
                <h2>{t.receipts.all}</h2>
                <ul className={columnsClass}>
                  {all.map((r) => (
                    <li key={r.number} className="border-b border-border">
                      <Link to={`/administration/tickets/${encodeURIComponent(r.number)}`} className="flex min-h-16 items-center gap-3 py-2">
                        <ShopMark from={r} />
                        <span className="min-w-0 flex-1">
                          <span className="block font-semibold">{dayWithYear(r.purchasedAt)}</span>
                          <span className="flex items-start gap-1.5 text-sm text-text-muted">
                            <WayOf channel={r.channel} unseen />
                            <span className="min-w-0">
                              {t.receipts.shop(r)}, {t.receipts.lines(r.lineCount)}
                              {r.invalidated && <span className="font-semibold text-alert">, {t.receipts.invalidated}</span>}
                              {r.problem && !r.invalidated && <span className="font-semibold text-alert">, {t.receipts.notReread}</span>}
                            </span>
                          </span>
                        </span>
                        <span className={`tabular-nums ${r.invalidated ? 'text-text-muted line-through' : 'font-semibold'}`}>{money(r.totalCents)}</span>
                        <Icon name="next" size={20} />
                      </Link>
                    </li>
                  ))}
                </ul>
              </section>
              {!shop && <RereadAll />}
            </>
          )}
        </>
      ) : (
        <div className="flex flex-col items-start gap-4">
          {shop && <p className="font-semibold">{t.receipts.shop(shop)}</p>}
          <h1>{t.receipts.empty}</h1>
          {!shop && <p>{t.receipts.emptyText}</p>}
          <ButtonLink to="/administration">{t.receipts.collect}</ButtonLink>
        </div>
      )}
      {failed.length > 0 && !searchable(words) && <Unreadable mails={failed} />}
    </Screen>
  )
}

/** Starts a collection that reads every receipt again, and shows it. */
export function RereadAll() {
  const navigate = useNavigate()
  const [asking, setAsking] = useState(false)
  const me = useQuery({ queryKey: ['me'], queryFn: api.me, staleTime: Infinity })
  const scans = useScans()
  const start = useMutation({
    mutationFn: api.rereadAll,
    onSuccess: ({ id }) => void navigate(`/administration/collectes/${id}`),
    onError: () => void scans.refetch(),
  })
  if (!me.data || !scans.data) return null
  if (!me.data.canScan) return <p className="text-text-muted">{t.scans.noMailbox}</p>
  const running = scans.data.some((s) => s.status === 'running')
  // Someone, or the schedule, was faster: the sentence about the collection in progress tells it.
  const busy = start.error instanceof ClientResponseError && start.error.status === 409
  return (
    <section className="flex flex-col gap-3 lg:max-w-lg">
      {asking && !running ? (
        <>
          <p>{t.receipts.rereadAllText}</p>
          <div className="grid grid-cols-2 gap-3">
            <Button autoFocus disabled={start.isPending} onClick={() => start.mutate()}>{t.receipts.rereadAllConfirm}</Button>
            <Button tone="plain" onClick={() => setAsking(false)}>{t.receipts.cancel}</Button>
          </div>
        </>
      ) : (
        <Button tone="plain" className="self-start" disabled={running} onClick={() => setAsking(true)}>{t.receipts.rereadAll}</Button>
      )}
      <p role="status" className="text-text-muted empty:hidden">{running && t.scans.busy}</p>
      <Problem show={start.isError && !busy} />
    </section>
  )
}

/** The mails that gave no receipt, by reason, with what to do. */
export function Unreadable({ mails }: { mails: MailTrace[] }) {
  return (
    <section className="flex flex-col gap-5">
      <h2>{t.receipts.unreadable(mails.length)}</h2>
      {byReason(mails).map((group) => (
        <div key={group.why} className="flex flex-col gap-1">
          <h3 className="font-semibold text-alert">{t.receipts.why[group.why].title} ({group.mails.length})</h3>
          <p className="lg:max-w-3xl">{t.receipts.why[group.why].advice}</p>
          <details>
            <summary className="flex min-h-11 cursor-pointer items-center font-semibold text-primary underline decoration-border decoration-2 underline-offset-4">{t.receipts.showMails(group.mails.length)}</summary>
            <ul className={columnsClass}>
              {group.mails.map((m) => <li key={m.id} className="border-b border-border py-3"><Mail mail={m} /></li>)}
            </ul>
          </details>
        </div>
      ))}
    </section>
  )
}

/** A mail as recorded, with the files kept of it. */
function Mail({ mail }: { mail: MailTrace }) {
  return (
    <div className="flex flex-col gap-1">
      <p className="font-semibold break-words">{mail.subject || t.receipts.noSubject}</p>
      {mail.sentAt && <p>{t.receipts.sentOn(mail.sentAt)}</p>}
      {t.receipts.details(detailsOf(mail.error)).map((detail) => <p key={detail} className="break-words text-alert">{detail}</p>)}
      <p className="text-sm text-text-muted">{t.receipts.source(mail)} {t.receipts.readOn(mail.at, mail.readerVersion)}</p>
      {mail.error && <p className="font-mono text-xs break-words text-text-muted">{mail.error}</p>}
      <p className="font-mono text-xs break-all text-text-muted">{mail.messageId}</p>
      {mail.kept.length > 0 ? (
        <div className="flex flex-wrap gap-x-5">
          {mail.kept.map((kind) => (
            <Download key={kind} path={`imports/${mail.id}/${kind}`} name={`${mail.id}${extensions[kind]}`}>{t.receipts.files[kind]}</Download>
          ))}
        </div>
      ) : (
        <p className="text-sm text-text-muted">{t.receipts.nothingKept}</p>
      )}
    </div>
  )
}

const extensions: Record<SourceKind, string> = { pdf: '.pdf', text: '.txt', mail: '.eml' }

function Download({ path, name, children }: { path: string; name: string; children: ReactNode }) {
  const [state, setState] = useState<'idle' | 'busy' | 'failed'>('idle')
  // Not a mutation: nothing changes, no screen has to refresh.
  const save = async () => {
    setState('busy')
    try {
      const url = URL.createObjectURL(await api.file(path))
      const link = document.createElement('a')
      link.href = url
      link.download = name
      link.click()
      setTimeout(() => URL.revokeObjectURL(url), 60_000)
      setState('idle')
    } catch {
      setState('failed')
    }
  }
  return (
    <span className="flex flex-col items-start">
      <Button tone="quiet" disabled={state === 'busy'} onClick={() => void save()}>{children}</Button>
      <span role="alert" className="text-sm font-semibold text-alert empty:hidden">{state === 'failed' ? t.receipts.downloadFailed : ''}</span>
    </span>
  )
}

export function ReceiptPage() {
  const { number = '' } = useParams()
  const receipt = useQuery({ queryKey: ['receipts', number], queryFn: () => api.receipt(number) })
  if (receipt.isPending) return <Loading />
  if (receipt.isError) {
    return <Screen wide><BackLink to="/administration/tickets" /><Failure retry={() => void receipt.refetch()} /></Screen>
  }
  const r = receipt.data
  return (
    <Screen wide>
      <BackLink to="/administration/tickets" />
      <Columns>
        <Column>
          <h1>{t.receipts.one(r)}</h1>
          {r.invalidated && (
            <div className="flex flex-col gap-1">
              <p className="font-semibold text-alert">{t.receipts.waiting}</p>
              {r.problem && <p className="break-words">{t.receipts.problem(r.problem)}</p>}
            </div>
          )}
          {!r.invalidated && r.problem && (
            <div className="flex flex-col gap-1">
              <p className="font-semibold break-words text-alert">{t.receipts.problem(r.problem)}</p>
              <p>{t.receipts.kept}</p>
            </div>
          )}
          <Paper receipt={r} />
        </Column>
        <Column>
          <section className="flex flex-col gap-2">
            <h2>{t.receipts.check}</h2>
            <p className="text-text-muted">{t.receipts.checkText}</p>
            {r.text ? (
              <pre tabIndex={0} aria-label={t.receipts.text} className="max-h-96 overflow-auto rounded-card bg-surface p-4 font-mono text-xs ring-1 ring-border ring-inset">{r.text}</pre>
            ) : (
              <p>{t.receipts.noText}</p>
            )}
            {r.hasPdf ? (
              <Download path={`receipts/${encodeURIComponent(r.number)}/pdf`} name={`${r.number}.pdf`}>{t.receipts.pdf}</Download>
            ) : (
              <p>{t.receipts.noPdf}</p>
            )}
          </section>
          <section className="flex flex-col gap-2">
            <h2>{t.receipts.capture}</h2>
            <p>{t.receipts.number} <span className="font-mono text-sm break-all">{r.number}</span></p>
            <p>{t.receipts.source(r)}</p>
            {r.readAt && <p>{t.receipts.readOn(r.readAt, r.readerVersion)}</p>}
            {/* A file given in the app has no mail. */}
            {(r.channel !== 'upload' || r.mails.length > 0) && <h3 className="mt-2 font-semibold">{t.receipts.mails}</h3>}
            {r.mails.length > 0 ? r.mails.map((m) => <Mail key={m.id} mail={m} />) : r.channel !== 'upload' && <p>{t.receipts.noMail}</p>}
          </section>
          <Invalidate key={String(r.invalidated && !r.problem)} receipt={r} />
        </Column>
      </Columns>
    </Screen>
  )
}

/** Consecutive lines of a department, in printed order. */
export function sections(lines: ReceiptLine[]): { department: string; lines: ReceiptLine[] }[] {
  const out: { department: string; lines: ReceiptLine[] }[] = []
  for (const l of lines) {
    const last = out.at(-1)
    if (last?.department === l.department) last.lines.push(l)
    else out.push({ department: l.department, lines: [l] })
  }
  return out
}

function Paper({ receipt: r }: { receipt: ReceiptDetail }) {
  return (
    <article className="drop-shadow-paper">
      <div className="flex flex-col gap-4 bg-surface px-5 pt-6 pb-9 paper">
        <header className="text-center">
          <p className="font-semibold">{t.receipts.store(r)}</p>
          <p className="text-text-muted">{t.receipts.at(r)}</p>
        </header>
        {sections(r.lines).map((s, i) => (
          <section key={i} className="border-t-2 border-dashed border-border pt-3">
            {s.department && <h2 className="text-sm text-text-muted">{department(s.department)}</h2>}
            <ul>
              {s.lines.map((l, n) => (
                <li key={n} className="py-1">
                  <div className="flex justify-between gap-4">
                    <span className="min-w-0 break-words">{l.label}</span>
                    <span className="tabular-nums">{money(l.cents)}</span>
                  </div>
                  <p className="text-sm text-text-muted">{t.receipts.quantity(l)}</p>
                </li>
              ))}
            </ul>
          </section>
        ))}
        <footer className="border-t border-border pt-3">
          <p className={`flex justify-between text-2xl font-bold ${r.invalidated ? 'text-text-muted line-through' : ''}`}>
            <span>{t.receipts.total}</span>
            <span className="tabular-nums">{money(r.totalCents)}</span>
          </p>
          <p className="text-text-muted">{t.receipts.pieces(r.lineCount, r.pieces)}</p>
        </footer>
      </div>
    </article>
  )
}

function Invalidate({ receipt }: { receipt: ReceiptDetail }) {
  const [asking, setAsking] = useState(false)
  const invalidate = useMutation({ mutationFn: api.invalidate })
  if (receipt.invalidated && !receipt.problem) return <p role="status" className="font-semibold">{t.receipts.queued}</p>
  if (!asking) {
    return <Button tone="plain" className="self-start" onClick={() => setAsking(true)}>{receipt.invalidated ? t.receipts.again : t.receipts.invalidate}</Button>
  }
  return (
    <section className="flex flex-col gap-3 lg:max-w-lg">
      <p>{t.receipts.confirmText}</p>
      <div className="grid grid-cols-2 gap-3">
        <Button autoFocus disabled={invalidate.isPending} onClick={() => invalidate.mutate(receipt.number)}>{t.receipts.confirm}</Button>
        <Button tone="plain" onClick={() => setAsking(false)}>{t.receipts.cancel}</Button>
      </div>
      <Problem show={invalidate.isError} />
    </section>
  )
}
