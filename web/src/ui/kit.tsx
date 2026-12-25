import type { ComponentProps, MouseEvent, ReactNode } from 'react'
import { Link, useLocation, useNavigate } from 'react-router'
import { t } from '../i18n'

type Tone = 'primary' | 'plain' | 'quiet'

const tones: Record<Tone, string> = {
  primary: 'px-4 bg-primary text-on-primary active:brightness-90',
  plain: 'px-4 bg-surface text-primary ring-1 ring-inset ring-primary active:bg-muted',
  quiet: 'text-primary underline decoration-border decoration-2 underline-offset-4 active:text-text',
}

const shape = 'inline-flex min-h-12 items-center justify-center gap-2 rounded-full text-center font-semibold transition-colors'

export function Button({ tone = 'primary', className = '', ...rest }: ComponentProps<'button'> & { tone?: Tone }) {
  return <button type="button" className={`${shape} ${tones[tone]} disabled:opacity-50 ${className}`} {...rest} />
}

export function ButtonLink({ tone = 'primary', className = '', ...rest }: ComponentProps<typeof Link> & { tone?: Tone }) {
  return <Link className={`${shape} ${tones[tone]} ${className}`} {...rest} />
}

/** The whole window: the bar, then a screen. Clipped: a card being swiped must not widen the page. */
export function Page({ children }: { children: ReactNode }) {
  return <div className="flex min-h-dvh flex-col overflow-x-clip">{children}</div>
}

/** One column, as on a phone. `wide`: from 1024 px, the whole window, that the screen shares out itself. */
export function Screen({ wide = false, children }: { wide?: boolean; children: ReactNode }) {
  return <main className={`${wide ? 'lg:max-w-480' : ''} dots mx-auto flex w-full max-w-lg flex-1 flex-col gap-6 px-5 pt-7 pb-[calc(3rem+env(safe-area-inset-bottom))]`}>{children}</main>
}

/** From 1024 px, what one does on the left, what one looks at on the right. Under it, as if it was not there. */
export function Columns({ children }: { children: ReactNode }) {
  return <div className="contents lg:grid lg:grid-cols-[minmax(0,30rem)_minmax(0,1fr)] lg:items-start lg:gap-x-12">{children}</div>
}

export function Column({ children }: { children: ReactNode }) {
  return <div className="contents lg:flex lg:min-w-0 lg:flex-col lg:gap-6">{children}</div>
}

/** For a list: from 1024 px, as many columns as fit, read row by row. */
export const columnsClass = 'lg:grid lg:grid-cols-[repeat(auto-fill,minmax(20rem,1fr))] lg:gap-x-8'

/** With `previous`, it goes to the screen one comes from, and to `to` when there is none in the app. */
export function BackLink({ to, previous = false }: { to: string; previous?: boolean }) {
  const navigate = useNavigate()
  const { key } = useLocation()
  const goBack = (event: MouseEvent) => {
    // The first address opened has this key. A new tab must still get a link.
    if (!previous || key === 'default' || event.ctrlKey || event.metaKey || event.shiftKey) return
    event.preventDefault()
    void navigate(-1)
  }
  return (
    <Link to={to} onClick={goBack} className="-ml-1 inline-flex min-h-11 items-center gap-1 self-start font-semibold text-primary">
      <Icon name="back" /> {t.back}
    </Link>
  )
}

export function Loading() {
  return (
    <p role="status" className="py-16 text-center text-text-muted">
      {t.loading}
    </p>
  )
}

export function Failure({ retry }: { retry: () => void }) {
  return (
    <div role="alert" className="flex flex-col items-start gap-4 py-10">
      <p>{t.offline}</p>
      <Button onClick={retry}>{t.retry}</Button>
    </div>
  )
}

export function Problem({ show }: { show: boolean }) {
  return (
    <p role="alert" className="font-semibold text-alert empty:hidden">
      {show ? t.actionFailed : ''}
    </p>
  )
}

export const cardClass = 'rounded-card bg-surface ring-1 ring-border ring-inset shadow-card'

export const fieldClass =
  'min-h-12 w-full rounded-card bg-surface px-4 text-base ring-1 ring-inset ring-border placeholder:text-text-muted focus:ring-2 focus:ring-primary focus:outline-none'

const paths = {
  back: 'M15 5l-7 7 7 7',
  next: 'M9 5l7 7-7 7',
  check: 'M5 13l4.5 4.5L19 7',
  close: 'M6 6l12 12M18 6L6 18',
  down: 'M6 9l6 6 6-6',
  menu: 'M4 7h16M4 12h16M4 17h16',
  mail: 'M3 6h18v12H3zM3 7l9 7 9-7',
  forward: 'M14 5l6 6-6 6M20 11H9a5 5 0 00-5 5v2',
  upload: 'M12 16V4M7 9l5-5 5 5M4 16v4h16v-4',
  file: 'M6 2h8l5 5v15H6zM14 2v5h5',
  sun: 'M12 8a4 4 0 100 8 4 4 0 000-8zM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.4 1.4M17.6 17.6L19 19M5 19l1.4-1.4M17.6 6.4L19 5',
  moon: 'M20 14.5A8.5 8.5 0 019.5 4a8.5 8.5 0 1010.5 10.5z',
}

export function Icon({ name, size = 24 }: { name: keyof typeof paths; size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={paths[name]} />
    </svg>
  )
}
