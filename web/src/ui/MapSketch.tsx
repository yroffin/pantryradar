import type { ReactNode } from 'react'
import { t } from '../i18n'
import { colourOf } from './Jar'
import { Icon } from './kit'
import { Levelled } from './Level'
import { Pack } from './Pack'
import { Legend, Mark } from './sketch'

// Small drawings of the map for the guide, with the shapes of StoreMap and without its library.

const e = t.guide.plan.example
const lit = 'bg-highlight/30 outline-3 outline-highlight'

function PackOf({ family, product, size = 34 }: { family: string; product?: string | undefined; size?: number }) {
  return (
    <span className="flex min-w-0 flex-col items-center text-center text-xs leading-tight">
      <Pack colour={colourOf(family)} size={size} />
      {product && <span className="mt-1 text-text-muted">{product}</span>}
    </span>
  )
}

function Family({ name, products = 1, received = false }: { name: string; products?: number; received?: boolean }) {
  return (
    <span className={`flex flex-col items-center gap-1 rounded-lg border-2 border-dashed border-text-muted/50 px-2 py-1.5 ${received ? lit : ''}`}>
      <span className="flex gap-1">{Array.from({ length: products }, (_, i) => <PackOf key={i} family={name} size={26} />)}</span>
      <Levelled level="family" size={12} className="text-xs leading-none font-semibold">{name}</Levelled>
    </span>
  )
}

function Aisle({ name, received = false, children }: { name: string; received?: boolean; children?: ReactNode }) {
  return (
    <span className={`relative flex min-w-0 flex-col gap-2 rounded-xl p-2.5 ring-2 ring-border ${received ? lit : 'bg-surface'}`}>
      <span className="absolute top-2.5 left-0 h-4 w-1 rounded-r-full bg-primary" />
      <Levelled level="aisle" size={14} className="pl-1 text-sm leading-tight font-bold">{name}</Levelled>
      {children && <span className="flex flex-wrap gap-1.5">{children}</span>}
    </span>
  )
}

function Free({ received = false }: { received?: boolean }) {
  return (
    <span className={`flex min-h-16 items-center justify-center rounded-xl p-2 text-center text-xs text-text-muted ${received ? lit : 'outline-2 outline-border outline-dashed'}`}>
      {t.plan.free}
    </span>
  )
}

/** What stands where, numbered as in the legend under it. */
export function MapParts() {
  return (
    <figure className="flex flex-col gap-4">
      <div aria-hidden="true" className="floor grid grid-cols-[1fr_1.7fr_1fr] items-stretch gap-3 rounded-2xl p-3 pt-4 ring-2 ring-border">
        <span className="relative flex flex-col gap-2 rounded-xl p-1.5 pt-4 outline-2 outline-border outline-dashed">
          <Mark n={1} />
          <span className="text-xs font-bold text-text-muted">{t.plan.reserve}</span>
          <span className="flex flex-col items-center gap-1.5 rounded-lg bg-surface p-1.5 ring-2 ring-border">
            <span className="text-xs text-text-muted">{e.crate}</span>
            <Family name={e.waiting} />
          </span>
        </span>
        <span className="relative">
          <Mark n={2} />
          <Aisle name={e.aisle}>
            <span className="relative"><Mark n={3} /><Family name={e.family} products={2} /></span>
            <Family name={e.other} />
          </Aisle>
        </span>
        <span className="relative grid"><Mark n={4} /><Free /></span>
      </div>
      <Legend parts={t.guide.plan.parts} levels={[undefined, 'aisle', 'family']} />
    </figure>
  )
}

const { family, product, crate, aisle } = t.guide.plan.moves
const moves = [
  { ...family, piece: <Family name={e.waiting} />, target: <Aisle name={e.aisle} received><Family name={e.other} /></Aisle> },
  { ...product, piece: <PackOf family={e.family} product={e.product} />, target: <Family name={e.other} received /> },
  { ...crate, piece: <Family name={e.waiting} />, target: <Free received /> },
  { ...aisle, piece: <Aisle name={e.aisle}><Family name={e.other} /></Aisle>, target: <Free received /> },
]

/** What is dragged, then what receives it, lit as on the map. */
export function MapMoves() {
  return (
    <ul className="flex flex-col gap-4">
      {moves.map((m) => (
        <li key={m.name} className="flex flex-col gap-3 rounded-2xl bg-surface p-4 ring-1 ring-border">
          <span aria-hidden="true" className="grid grid-cols-[1fr_auto_1fr] items-center justify-items-center gap-3">
            {m.piece}
            <span className="text-primary"><Icon name="next" size={28} /></span>
            <span className="grid w-full max-w-36 justify-items-stretch">{m.target}</span>
          </span>
          <span><span className="block font-semibold">{m.name}</span><span className="block text-text-muted">{m.text}</span></span>
        </li>
      ))}
    </ul>
  )
}

/** The same aisle at the three distances. */
export function MapZoom() {
  const [far, middle, near] = t.guide.plan.zoom
  const frame = 'flex h-28 w-full flex-col items-center justify-center gap-1.5 overflow-hidden rounded-xl bg-surface p-1.5 ring-2 ring-border'
  return (
    <ul className="grid grid-cols-3 gap-3 text-center text-sm">
      <li className="flex flex-col gap-2">
        <span aria-hidden="true" className={frame}>
          <Levelled level="aisle" size={16} className="font-bold">{e.aisle}</Levelled>
          <span className="flex gap-1">{[e.family, e.family, e.other].map((name, i) => <PackOf key={i} family={name} size={14} />)}</span>
        </span>
        {far}
      </li>
      <li className="flex flex-col gap-2">
        <span aria-hidden="true" className={frame}><Family name={e.family} products={2} /></span>
        {middle}
      </li>
      <li className="flex flex-col gap-2">
        <span aria-hidden="true" className={frame}><PackOf family={e.family} product={e.product} size={44} /></span>
        {near}
      </li>
    </ul>
  )
}
