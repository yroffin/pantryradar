import type { ReactNode } from 'react'
import { money, t } from '../i18n'
import { State } from '../screens/Upload'
import { cardClass, Icon } from './kit'
import { ShopClip, shopColour } from './Shop'

// Small drawings of Administration for the guide, with invented receipts.

const g = t.guide.admin

/** The steps of a collection, as on its page. */
export function CollectSketch() {
  const steps = Object.entries(t.scans.steps)
  return (
    <ol className={`${cardClass} p-4`}>
      {steps.map(([name, title], i) => (
        <li key={name} className="flex gap-3">
          <span aria-hidden="true" className="flex flex-col items-center">
            <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-on-primary"><Icon name="check" size={16} /></span>
            {i < steps.length - 1 && <span className="w-0.5 flex-1 bg-primary" />}
          </span>
          <span className={`pt-0.5 ${i < steps.length - 1 ? 'pb-4' : ''}`}>
            <span className="block font-semibold">{title}</span>
            <span className="block text-sm text-text-muted">{g.steps[name as keyof typeof g.steps]}</span>
          </span>
        </li>
      ))}
    </ol>
  )
}

/** The two steps of an upload, with invented files. */
export function UploadSketch() {
  const { files, load, lines, cents } = g.upload
  const number = (n: 1 | 2) => <span aria-hidden="true" className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-sm font-semibold text-on-primary">{n}</span>
  return (
    <ol className={`${cardClass} flex flex-col gap-5 p-4`}>
      <li className="flex gap-3">
        {number(1)}
        <div className="min-w-0 flex-1">
          <p className="pt-0.5 font-semibold">{t.uploads.steps[1]}</p>
          <ul>
            {files.map((f) => (
              <li key={f.name} className="flex items-center gap-2 border-b border-border py-2 text-sm">
                <span className="text-text-muted"><Icon name="file" size={18} /></span>
                <span className="min-w-0 flex-1 break-words">{f.name}</span>
                <State state={f.state} />
              </li>
            ))}
          </ul>
        </div>
      </li>
      <li className="flex gap-3">
        {number(2)}
        <div className="min-w-0 flex-1">
          <p className="pt-0.5 font-semibold">{t.uploads.steps[2]}</p>
          <p className="flex items-center gap-2 py-2 text-sm">
            <span aria-hidden="true" className="grid size-5 place-items-center rounded bg-primary text-on-primary"><Icon name="check" size={14} /></span>
            <span className="flex-1">{t.receipts.shop({ retailer: 'fourgon' })}, {t.receipts.lines(lines)}</span>
            <span className="font-semibold tabular-nums">{money(cents)}</span>
          </p>
          <span className="inline-block rounded-full bg-primary px-4 py-1.5 text-sm font-semibold text-on-primary">{load}</span>
        </div>
      </li>
    </ol>
  )
}

/** As on the strip of an invalidated receipt. */
function Cross() {
  return (
    <svg className="absolute inset-0 size-full" viewBox="0 0 10 10" preserveAspectRatio="none">
      <path d="M1 1l8 8M9 1l-8 8" stroke="var(--color-alert)" strokeWidth="2.5" vectorEffect="non-scaling-stroke" />
    </svg>
  )
}

const superU = { retailer: 'u', banner: '' } as const
const market = { retailer: 'carrefour', banner: 'market' } as const
const fourgon = { retailer: 'fourgon', banner: '' } as const
const strips = [
  { from: superU, slices: [14, 20] }, { from: market, slices: [34, 20] }, { from: superU, slices: [10, 12] },
  { from: superU, slices: [30, 22, 14, 16] }, { from: fourgon, slices: [14, 18] }, { from: superU, slices: [22, 30, 12] },
]
const crossed = 2

/** A strip per receipt, as long as its total, in the colour of its shop. */
export function RailSketch() {
  return (
    <div aria-hidden="true" className="rounded-card p-4 ring-1 ring-border ring-inset">
      <div className="border-t-4 border-primary" />
      <div className="flex items-start justify-between px-3">
        {strips.map(({ from, slices }, i) => (
          <span key={i} className="flex flex-col items-center">
            <ShopClip from={from} />
            <span className="relative flex w-6 flex-col gap-0.5 bg-surface p-0.5 pb-2 paper">
              {slices.map((height, k) => (
                <span key={k} style={{ height }} className={i === crossed ? 'hatched' : shopColour(from)} />
              ))}
              {i === crossed && <Cross />}
            </span>
          </span>
        ))}
      </div>
    </div>
  )
}

function Paper({ title, tone = '', children }: { title: string; tone?: string; children: ReactNode }) {
  return (
    <li className="flex min-w-0 flex-col items-center gap-2 text-center text-sm">
      <span aria-hidden="true" className="w-full drop-shadow-paper">
        <span className={`flex h-24 flex-col gap-2 bg-surface px-3 pt-3 paper ${tone}`}>{children}</span>
      </span>
      {title}
    </li>
  )
}

const Line = ({ width, colour = 'bg-border' }: { width: string; colour?: string }) => <span style={{ width }} className={`h-1.5 rounded-full ${colour}`} />

/** A receipt read badly, set aside, then read again. */
export function InvalidateSketch() {
  const { wrong, aside, again } = g.invalidate
  return (
    <ol className="grid grid-cols-3 gap-4">
      <Paper title={wrong}><Line width="90%" /><Line width="60%" colour="bg-alert" /><Line width="80%" /><Line width="70%" /></Paper>
      <Paper title={aside} tone="relative"><Line width="90%" /><Line width="60%" /><Line width="80%" /><Line width="70%" /><Cross /></Paper>
      <Paper title={again}><Line width="90%" /><Line width="75%" /><Line width="80%" /><span className="self-center text-primary"><Icon name="check" size={24} /></span></Paper>
    </ol>
  )
}
