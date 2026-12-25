import { useQuery } from '@tanstack/react-query'
import { useEffect, useId, useRef, useState, type ReactNode, type ToggleEvent } from 'react'
import { Link, useLocation } from 'react-router'
import { signOut } from '../api/auth'
import { api } from '../api/client'
import { t } from '../i18n'
import { Button, Icon } from './kit'
import { currentTheme, setTheme } from './theme'

interface Entry {
  to: string
  label: string
  selected: (path: string) => boolean
}

const under = (root: string) => (path: string) => path === root || path.startsWith(`${root}/`)
const inAdmin = under('/administration')
const inReceipts = under('/administration/tickets')

const screens: Entry[] = [
  { to: '/', label: t.menu.pantry, selected: (path) => path === '/' },
  { to: '/liste', label: t.menu.list, selected: under('/liste') },
  { to: '/habitudes', label: t.menu.habits, selected: under('/habitudes') },
  { to: '/plan', label: t.menu.plan, selected: under('/plan') },
]
const adminScreens: Entry[] = [
  { to: '/administration', label: t.menu.collect, selected: (path) => inAdmin(path) && !inReceipts(path) },
  { to: '/administration/tickets', label: t.menu.receipts, selected: inReceipts },
]

const guide: Entry = { to: '/guide', label: t.menu.guide, selected: under('/guide') }

/** The bar at the top of every screen. What follows the title depends on who is there. */
function Bar({ children }: { children?: ReactNode }) {
  return (
    <header className="sticky top-0 z-20 h-(--header) border-b border-border bg-surface pt-[env(safe-area-inset-top)]">
      <div className="flex h-full items-center gap-2 px-4">
        <img src="/icon.svg" alt="" width={34} height={34} className="shrink-0" />
        <p className="min-w-0 truncate lg:shrink-0 text-lg font-extrabold tracking-tight">{t.appName}</p>
        {/* Set at the build (ADR 0024): the version this browser runs, even behind the server. */}
        <p className="shrink-0 text-xs text-text-muted">{t.version(import.meta.env.VITE_APP_VERSION || 'dev')}</p>
        {children}
      </div>
    </header>
  )
}

/** Without `signIn`, there is nothing to start from here: a demo, or a sign-in in progress. */
export function SignedOutBar({ signIn, busy = false }: { signIn?: () => void; busy?: boolean }) {
  return (
    <Bar>
      <div className="ml-auto flex shrink-0 items-center gap-1">
        <ThemeButton />
        {signIn && <Button className="min-h-11 text-sm" disabled={busy} onClick={signIn}>{t.login.signIn}</Button>}
      </div>
    </Bar>
  )
}

export function SignedInBar() {
  return (
    <Bar>
      <nav aria-label={t.menu.title} className="ml-4 hidden shrink-0 items-center gap-1 lg:flex">
        {screens.map((entry) => <EntryLink key={entry.to} entry={entry} />)}
        <AdminMenu />
        <EntryLink entry={guide} />
      </nav>
      <div className="ml-auto flex min-w-0 items-center gap-3">
        <ThemeButton />
        <div className="hidden min-w-0 items-center gap-3 lg:flex"><Account /></div>
        <PhoneMenu />
      </div>
    </Bar>
  )
}

const entryClass = (selected: boolean) =>
  `flex min-h-11 items-center gap-1 rounded-card px-3 font-semibold ${selected ? 'bg-muted text-primary' : 'text-text-muted hover:text-text active:bg-muted'}`

function EntryLink({ entry, onClick }: { entry: Entry; onClick?: () => void }) {
  const selected = entry.selected(useLocation().pathname)
  return <Link to={entry.to} aria-current={selected ? 'page' : undefined} className={entryClass(selected)} onClick={onClick}>{entry.label}</Link>
}

/** The browser's popover closes on Escape or a click elsewhere, and tells its state on the button.
 *  Changing screen closes it too, with the back button of the browser included. */
function useMenu() {
  const id = useId()
  const box = useRef<HTMLDivElement>(null)
  const { pathname } = useLocation()
  const close = () => {
    if (box.current?.matches(':popover-open')) box.current.hidePopover()
  }
  useEffect(close, [pathname])
  return { id, box, close }
}

function AdminMenu() {
  const { id, box, close } = useMenu()
  const button = useRef<HTMLButtonElement>(null)
  const [left, setLeft] = useState(0)
  const selected = inAdmin(useLocation().pathname)
  const onBeforeToggle = (event: ToggleEvent) => {
    if (event.newState === 'open' && button.current) setLeft(button.current.getBoundingClientRect().left)
  }
  return (
    <>
      <button ref={button} type="button" popoverTarget={id} aria-current={selected ? 'true' : undefined} className={entryClass(selected)}>
        {t.menu.admin}
        <Icon name="down" size={18} />
      </button>
      <div
        ref={box} id={id} popover="auto" style={{ left }} onBeforeToggle={onBeforeToggle}
        className="fixed inset-auto top-(--header) m-0 mt-1 min-w-56 rounded-card bg-surface p-1.5 text-text ring-1 ring-border ring-inset shadow-card"
      >
        {adminScreens.map((entry) => <EntryLink key={entry.to} entry={entry} onClick={close} />)}
      </div>
    </>
  )
}

/** Everything the bar has no room for under 1024 px. */
function PhoneMenu() {
  const { id, box, close } = useMenu()
  const [open, setOpen] = useState(false)
  return (
    <div className="shrink-0 lg:hidden">
      <button type="button" popoverTarget={id} aria-label={t.menu.title} className="grid size-11 place-items-center rounded-full active:bg-muted">
        <Icon name={open ? 'close' : 'menu'} />
      </button>
      <div
        ref={box} id={id} popover="auto" onToggle={(event) => setOpen(event.newState === 'open')}
        className="fixed inset-auto top-(--header) left-0 m-0 max-h-[calc(100dvh-var(--header))] w-full overflow-y-auto border-b border-border bg-surface px-4 pt-2 pb-[calc(0.75rem+env(safe-area-inset-bottom))] text-text shadow-card"
      >
        <nav aria-label={t.menu.title}>
          {screens.map((entry) => <EntryLink key={entry.to} entry={entry} onClick={close} />)}
          <p className="flex min-h-11 items-center px-3 font-semibold text-text-muted">{t.menu.admin}</p>
          <div className="pl-4">
            {adminScreens.map((entry) => <EntryLink key={entry.to} entry={entry} onClick={close} />)}
          </div>
          <EntryLink entry={guide} onClick={close} />
        </nav>
        <div className="mt-2 flex items-center gap-3 border-t border-border pt-3"><Account /></div>
      </div>
    </div>
  )
}

/** Who is signed in, as the OpenID provider names them. Signing out needs neither their name nor
 *  the server. */
function Account() {
  const me = useQuery({ queryKey: ['me'], queryFn: api.me, staleTime: Infinity })
  const shownName = me.data && (me.data.name || me.data.email)
  return (
    <>
      {me.data && shownName && (
        <>
          <span aria-hidden="true" className="flex size-9 shrink-0 items-center justify-center rounded-full bg-primary font-semibold text-on-primary">
            {[...shownName][0]?.toLocaleUpperCase('fr')}
          </span>
          {/* The menu needs the room in a bar under 1280 px. */}
          <p className="min-w-0 leading-tight lg:max-xl:sr-only">
            <span className="block truncate font-semibold">{shownName}</span>
            {me.data.name && <span className="block truncate text-xs text-text-muted">{me.data.email}</span>}
          </p>
        </>
      )}
      <Button tone="quiet" className="ml-auto shrink-0 text-sm" onClick={signOut}>{t.account.signOut}</Button>
    </>
  )
}

function ThemeButton() {
  const [theme, show] = useState(currentTheme)
  const other = theme === 'dark' ? 'light' : 'dark'
  const change = () => {
    setTheme(other)
    show(other)
  }
  return (
    <button type="button" className="grid size-11 shrink-0 place-items-center rounded-full text-text-muted active:bg-muted" aria-label={other === 'light' ? t.account.toLight : t.account.toDark} onClick={change}>
      <Icon name={other === 'light' ? 'sun' : 'moon'} size={20} />
    </button>
  )
}
