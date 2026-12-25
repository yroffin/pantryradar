import { Component, lazy, Suspense, type ReactNode } from 'react'
import { dayWithYear, t } from '../i18n'
import type { HistoryChartProps } from './HistoryCharts'

const Charts = lazy(() => import('./HistoryCharts'))

/** A chart whose code did not arrive must not take the page away. */
class Guard extends Component<{ children: ReactNode }, { failed: boolean }> {
  override state = { failed: false }
  static getDerivedStateFromError() {
    return { failed: true }
  }
  override render() {
    return this.state.failed ? <p role="alert" className="text-text-muted">{t.item.chartFailed}</p> : this.props.children
  }
}

/** A chart, its place kept while it loads, and the same data as a list, newest first. */
export function HistoryChart(props: HistoryChartProps) {
  const entries = props.kind === 'purchases' ? props.days : props.points
  return (
    <>
      <Guard>
        <div className="h-60">
          <Suspense fallback={null}><Charts {...props} /></Suspense>
        </div>
      </Guard>
      <details>
        <summary className="flex min-h-11 cursor-pointer items-center font-semibold text-primary underline decoration-border decoration-2 underline-offset-4">{t.item.detail}</summary>
        <ul>
          {entries.map((e, i) => (
            <li key={i} className="border-b border-border py-2">
              <span className="font-semibold">{dayWithYear(e.on)}</span>
              <span className="block break-words text-text-muted">{e.text}</span>
            </li>
          )).reverse()}
        </ul>
      </details>
    </>
  )
}
