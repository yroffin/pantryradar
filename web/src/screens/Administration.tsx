import { useMutation, useQuery } from '@tanstack/react-query'
import { ClientResponseError } from 'pocketbase'
import { useId, useState, type ReactNode } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { api, type Scan, type ScanStep } from '../api/client'
import { refreshWhile, useScans } from '../api/scans'
import { choose } from '../api/uploads'
import { t } from '../i18n'
import { Reset } from './Reset'
import { DropZone } from '../ui/FilePicker'
import { BackLink, Button, cardClass, columnsClass, Failure, Icon, Loading, Problem, Screen } from '../ui/kit'
import { byShop, shopKey, ShopMark, WayIn } from '../ui/Shop'

export function Administration() {
  const navigate = useNavigate()
  const me = useQuery({ queryKey: ['me'], queryFn: api.me, staleTime: Infinity })
  const imports = useQuery({ queryKey: ['imports'], queryFn: api.imports })
  const scans = useScans()
  const receipts = useQuery({ queryKey: ['receipts'], queryFn: api.receipts })
  // For the next collection only: nothing keeps it.
  const [withoutDmarc, setWithoutDmarc] = useState(false)
  const hint = useId()
  const start = useMutation({
    mutationFn: api.scan,
    onSuccess: ({ id }) => void navigate(`/administration/collectes/${id}`),
    // Someone, or the schedule, was faster: show their collection.
    onError: () => void scans.refetch(),
  })
  if (me.isPending || scans.isPending) return <Loading />
  if (me.isError || scans.isError) {
    return <Screen wide><Failure retry={() => { void me.refetch(); void scans.refetch() }} /></Screen>
  }

  const failed = imports.data?.failed ?? []
  const running = scans.data.some((s) => s.status === 'running')
  const latest = scans.data.find((s) => s.origin !== 'upload')
  const locked = me.data.acceptWithoutDmarc
  const open = (files: File[]) => {
    choose(files)
    void navigate('/administration/fichiers')
  }
  return (
    <Screen wide>
      <div className="flex flex-col gap-3">
        <h1>{t.scans.title}</h1>
        <p className="text-text-muted">{t.scans.text}</p>
      </div>
      <section className="flex flex-col gap-3">
        <h2>{t.scans.feed}</h2>
        <div className="flex flex-col gap-4 lg:grid lg:grid-cols-2">
          <Source icon="mail" title={t.scans.byMail} text={t.scans.byMailText}>
            {me.data.canScan ? (
              <>
                {me.data.forwardTo && <p className="text-sm text-text-muted">{t.scans.forwardTo} <span className="font-semibold break-all text-text">{me.data.forwardTo}</span></p>}
                {me.data.scanMaxDays > 0 && <p className="text-sm text-text-muted">{t.scans.limit(me.data.scanMaxDays)}</p>}
                {withoutDmarc && !locked && <p className="text-sm font-semibold">{t.scans.withoutDmarcOn}</p>}
                <Button className="mt-auto lg:min-w-80 lg:self-start" disabled={start.isPending || running} onClick={() => start.mutate(withoutDmarc)}>{t.scans.start}</Button>
              </>
            ) : (
              <p>{t.scans.noMailbox}</p>
            )}
            <p role="status" className="empty:hidden">
              {running ? t.scans.busy : latest && <span className="text-text-muted">{t.scans.latest(latest)}</span>}
            </p>
            <Problem show={start.isError && !alreadyRunning(start.error)} />
            {failed.length > 0 && <p className="text-alert">{t.scans.unreadableMails(failed.length)}</p>}
          </Source>
          <Source icon="upload" title={t.scans.byFile} text={t.scans.byFileText}><DropZone onPick={open} /></Source>
        </div>
      </section>
      {receipts.data && (
        <section className="flex flex-col gap-3">
          <h2>{t.scans.shops}</h2>
          <ul className="flex flex-col gap-4 lg:grid lg:grid-cols-[repeat(auto-fit,minmax(14rem,1fr))]">
            {byShop(receipts.data, failed).map((s) => <li key={shopKey(s.shop)} className="flex"><ShopCard {...s} /></li>)}
          </ul>
        </section>
      )}
      {scans.data.length > 0 && (
        <section>
          <h2>{t.scans.history}</h2>
          <ul className={columnsClass}>
            {scans.data.map((s) => (
              <li key={s.id} className="border-b border-border">
                <Link to={`/administration/collectes/${s.id}`} className="flex min-h-16 items-center gap-3 py-2">
                  <span className="text-primary"><Icon name={s.origin === 'upload' ? 'upload' : 'mail'} size={20} /></span>
                  <span className="sr-only">{t.scans.kind(s)}</span>
                  <span className="flex-1">
                    <span className="block font-semibold">{t.scans.date(s.startedAt)}</span>
                    <span className="block text-sm text-text-muted">
                      <Result scan={s} />
                      {t.scans.outcome(s)}
                    </span>
                  </span>
                  <Icon name="next" size={20} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      <div className="border-t border-border">
        <Link to="/administration/tickets" className="flex min-h-16 items-center gap-3 border-b border-border py-2">
          <span className="flex-1">
            <span className="block font-semibold">{t.receipts.link}</span>
            <span className="block text-sm text-text-muted">{t.receipts.linkText}</span>
          </span>
          <Icon name="next" size={20} />
        </Link>
      </div>
      {me.data.canScan && (
        <div className="lg:max-w-prose">
          <label className="flex min-h-11 cursor-pointer items-center gap-3 has-disabled:cursor-default">
            <input type="checkbox" className="size-6 shrink-0 accent-primary" checked={withoutDmarc || locked} disabled={locked} onChange={(e) => setWithoutDmarc(e.target.checked)} aria-describedby={hint} />
            {t.scans.withoutDmarc}
          </label>
          <p id={hint} className="pl-9 text-sm text-text-muted">{locked ? t.scans.withoutDmarcSet : t.scans.withoutDmarcText}</p>
        </div>
      )}
      <Reset />
    </Screen>
  )
}

/** A way to bring purchases in. */
function Source({ icon, title, text, children }: { icon: 'mail' | 'upload'; title: string; text: string; children: ReactNode }) {
  return (
    <div className={`${cardClass} flex flex-col gap-4 p-5`}>
      <div className="flex items-start gap-3">
        <span className="mt-0.5 text-primary"><Icon name={icon} /></span>
        <div><h3 className="text-lg font-bold">{title}</h3><p className="text-text-muted">{text}</p></div>
      </div>
      {children}
    </div>
  )
}

/** Leads to the receipts of this shop. */
function ShopCard({ shop, count, last, ways, unreadable }: ReturnType<typeof byShop>[number]) {
  return (
    <Link to={`/administration/tickets?enseigne=${shopKey(shop)}`} className={`${cardClass} flex flex-1 flex-col gap-3 p-4 active:bg-muted`}>
      <span className="flex items-center gap-3"><ShopMark from={shop} /><span className="leading-tight font-bold">{t.receipts.shop(shop)}</span></span>
      <span className="flex flex-wrap gap-2">{ways.map((way) => <WayIn key={way} way={way} />)}</span>
      <span>
        <span className="block font-semibold">{t.scans.came(shop.retailer, count)}</span>
        <span className="block text-sm text-text-muted">{t.scans.last(last)}</span>
        {unreadable > 0 && <span className="block text-sm font-semibold text-alert">{t.scans.unreadable(unreadable)}</span>}
      </span>
    </Link>
  )
}

/** Not a problem: the screen shows the collection in progress. */
const alreadyRunning = (error: Error | null) => error instanceof ClientResponseError && error.status === 409

const resultTones: Record<Scan['status'], string> = {
  running: 'text-primary',
  done: 'text-text',
  incomplete: 'text-alert',
  failed: 'text-alert',
}

function Result({ scan }: { scan: Scan }) {
  return <span className={`font-semibold ${resultTones[scan.status]}`}>{t.scans.status[scan.status]}</span>
}

export function ScanPage() {
  const { id = '' } = useParams()
  const scan = useQuery({
    queryKey: ['scans', id],
    queryFn: () => api.scanRun(id),
    refetchInterval: (q) => refreshWhile(q.state.data?.status === 'running'),
  })
  if (scan.isPending) return <Loading />
  // Loading files opens no mailbox.
  const steps = (scan.data?.steps ?? []).filter((s) => scan.data?.origin !== 'upload' || (s.name !== 'open' && s.name !== 'search'))
  return (
    <Screen>
      <BackLink to="/administration" />
      {scan.isError ? (
        <Failure retry={() => void scan.refetch()} />
      ) : (
        <>
          <div className="flex flex-col gap-3">
            <h1>{t.scans.date(scan.data.startedAt)}</h1>
            <p role="status" className="text-text-muted">
              <Result scan={scan.data} />, {t.scans.origin[scan.data.origin]}
              {scan.data.status !== 'running' && `, ${t.scans.duration(scan.data.ms)}`}
            </p>
          </div>
          <ol>
            {steps.map((step, i) => (
              <Step key={step.name} step={step} last={i === steps.length - 1}>
                {t.scans.detail(step.name, scan.data)}
              </Step>
            ))}
          </ol>
        </>
      )}
    </Screen>
  )
}

const marks: Record<ScanStep['state'], string> = {
  waiting: 'border-2 border-border',
  skipped: 'border-2 border-border',
  running: 'border-3 border-primary motion-safe:animate-pulse',
  done: 'bg-primary text-on-primary',
  failed: 'bg-alert text-background',
}

function Step({ step, last, children }: { step: ScanStep; last: boolean; children: ReactNode }) {
  const idle = step.state === 'waiting' || step.state === 'skipped'
  const ran = step.state === 'done' || step.state === 'failed'
  return (
    <li className="flex gap-4" aria-current={step.state === 'running' ? 'step' : undefined}>
      <div className="flex flex-col items-center">
        <span className={`flex size-8 shrink-0 items-center justify-center rounded-full ${marks[step.state]}`}>
          {step.state === 'done' && <Icon name="check" size={18} />}
          {step.state === 'failed' && <Icon name="close" size={18} />}
        </span>
        {!last && <span className={`w-0.5 flex-1 ${step.state === 'done' ? 'bg-primary' : 'bg-muted'}`} />}
      </div>
      <div className={`min-w-0 pt-0.5 ${last ? '' : 'pb-6'}`}>
        <h2 className={idle ? 'text-text-muted' : ''}>{t.scans.steps[step.name]}</h2>
        {step.state !== 'done' && (
          <p className={step.state === 'failed' ? 'font-semibold text-alert' : step.state === 'running' ? 'font-semibold text-primary' : 'text-sm text-text-muted'}>
            {t.scans.state[step.state]}
          </p>
        )}
        {!idle && <p className="break-words empty:hidden">{children}</p>}
        {ran && (
          <p className="text-sm text-text-muted">
            {step.state === 'done' && <span className="sr-only">{t.scans.state.done}, </span>}
            {t.scans.duration(step.ms)}
          </p>
        )}
      </div>
    </li>
  )
}
