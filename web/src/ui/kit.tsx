import type { ComponentProps, ReactNode } from 'react'
import { Link } from 'react-router'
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

export function Screen({ children }: { children: ReactNode }) {
  return <main className="dots mx-auto flex w-full max-w-lg flex-1 flex-col gap-6 px-5 pt-[max(1.75rem,env(safe-area-inset-top))] pb-32 [header~&]:pt-7">{children}</main>
}

export function BackLink({ to }: { to: string }) {
  return (
    <Link to={to} className="-ml-1 inline-flex min-h-11 items-center gap-1 self-start font-semibold text-primary">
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
  pantry: 'M4 4h16v16H4zM4 12h16M8 8h2M8 16h2',
  list: 'M9 6h11M9 12h11M9 18h11M4 6h.01M4 12h.01M4 18h.01',
  plan: 'M9 4L3 6.5V20l6-2.5 6 2.5 6-2.5V4l-6 2.5zM9 4v13.5M15 6.5V20',
  admin: 'M4 7h9M17 7h3M15 5v4M4 17h3M11 17h9M9 15v4',
  sun: 'M12 8a4 4 0 100 8 4 4 0 000-8zM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.4 1.4M17.6 17.6L19 19M5 19l1.4-1.4M17.6 6.4L19 5',
  moon: 'M20 14.5A8.5 8.5 0 019.5 4a8.5 8.5 0 1010.5 10.5z',
  habits: 'M4 19V11M10 19V5M16 19v-6M21 19H3',
}

export function Icon({ name, size = 24 }: { name: keyof typeof paths; size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={paths[name]} />
    </svg>
  )
}
