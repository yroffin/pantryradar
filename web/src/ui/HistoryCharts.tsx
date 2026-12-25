import { CartesianGrid, ComposedChart, Bar, Line, ReferenceDot, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts'
import { decimal, money } from '../i18n'
import { dayText, extremes, priceScale, quantityScale, timeTicks, type PricePoint, type PurchaseDay, type Scale, type Span, type Tick } from './history'

// The only module that imports Recharts: it is loaded apart, by HistoryChart (ADR 0016).

const color = { data: 'var(--color-primary)', active: 'var(--color-highlight)', grid: 'var(--color-border)', text: 'var(--color-text-muted)', ink: 'var(--color-text)', ground: 'var(--color-background)' }
const margin = { top: 8, right: 4, bottom: 0, left: 0 }

export type HistoryChartProps =
  | { kind: 'purchases'; days: PurchaseDay[]; span: Span; label: string }
  | { kind: 'prices'; points: PricePoint[]; label: string }

export default function HistoryCharts(props: HistoryChartProps) {
  return props.kind === 'purchases' ? <Purchases {...props} /> : <Prices {...props} />
}

function DateLabel({ x = 0, y = 0, payload, ticks }: { x?: number | string; y?: number | string; payload?: { value: number }; ticks: Tick[] }) {
  const tick = ticks.find((k) => k.at === payload?.value)
  if (!tick?.label) return null
  return (
    <text x={x} y={Number(y) + 10} textAnchor="middle" fontSize={12} fill={color.text}>
      <tspan>{tick.label}</tspan>
      {tick.year && <tspan x={x} dy={15} fontWeight={650} fill={color.ink}>{tick.year}</tspan>}
    </text>
  )
}

/** The axes, which Recharts wants as direct children: hence functions, not components. */
const dateAxis = (span: Span, ticks: Tick[], padding: number) => (
  <XAxis dataKey="at" type="number" scale="time" domain={[span.start, span.end]} ticks={ticks.map((k) => k.at)} interval={0} height={40}
    padding={{ left: padding, right: padding }} tickLine={false} axisLine={{ stroke: color.data, strokeWidth: 2 }} tick={<DateLabel ticks={ticks} />} />
)
const valueAxis = (scale: Scale, format: (n: number) => string, width: number) => (
  <YAxis type="number" domain={scale.domain} ticks={scale.ticks} interval={0} allowDataOverflow width={width} tickFormatter={format}
    tickLine={false} axisLine={false} tick={{ fontSize: 12, fill: color.text }} />
)
const grid = <CartesianGrid stroke={color.grid} />
const tooltip = (entries: (PurchaseDay | PricePoint)[]) => (
  <Tooltip isAnimationActive={false} cursor={{ stroke: color.ink, strokeWidth: 1 }} position={{ y: 0 }} allowEscapeViewBox={{ x: false, y: true }}
    content={({ active, label }) => (active ? <DayTip day={dayText(entries, Number(label))} /> : null)} />
)

function DayTip({ day }: { day: ReturnType<typeof dayText> }) {
  if (!day) return null
  return (
    // Above the plot: it must not hide the curve.
    <div className="w-max max-w-60 -translate-y-full rounded-xl bg-text px-3 py-2 text-sm text-background">
      <p className="font-semibold">{day.date}</p>
      {day.lines.map((line, i) => <p key={i} className="break-words">{line}</p>)}
    </div>
  )
}

function Purchases({ days, span, label }: { days: PurchaseDay[]; span: Span; label: string }) {
  return (
    <ResponsiveContainer width="100%" height="100%">
      <ComposedChart data={days} margin={margin} title={label}>
        {grid}
        {dateAxis(span, timeTicks(span), 8)}
        {valueAxis(quantityScale(days.map((d) => d.quantity)), (n) => decimal.format(n), 28)}
        {tooltip(days)}
        <Bar dataKey="quantity" barSize={6} radius={[3, 3, 0, 0]} fill={color.data} isAnimationActive={false}
          activeBar={{ fill: color.active, stroke: color.data, strokeWidth: 1.5 }} />
      </ComposedChart>
    </ResponsiveContainer>
  )
}

function Prices({ points, label }: { points: PricePoint[]; label: string }) {
  const span = { start: points[0]?.at ?? 0, end: points.at(-1)?.at ?? 0 }
  const ends = extremes(points)
  const mark = (p: PricePoint, position: 'top' | 'bottom') => (
    <ReferenceDot x={p.at} y={p.cents} r={4} fill={color.active} stroke={color.data} strokeWidth={2}
      label={{ value: money(p.cents), position, fontSize: 12, fontWeight: 650, fill: color.ink, stroke: color.ground, strokeWidth: 4, paintOrder: 'stroke' }} />
  )
  return (
    <ResponsiveContainer width="100%" height="100%">
      <ComposedChart data={points} margin={margin} title={label}>
        {grid}
        {dateAxis(span, timeTicks(span), 24)}
        {valueAxis(priceScale(points.map((p) => p.cents)), money, 58)}
        {tooltip(points)}
        <Line dataKey="cents" type="stepAfter" stroke={color.data} strokeWidth={2} isAnimationActive={false}
          dot={points.length <= 40 && { r: 2.5, fill: color.data, stroke: color.data }} activeDot={{ r: 5, fill: color.active, stroke: color.data, strokeWidth: 2 }} />
        {ends && mark(ends.low, 'bottom')}
        {ends && mark(ends.high, 'top')}
      </ComposedChart>
    </ResponsiveContainer>
  )
}
