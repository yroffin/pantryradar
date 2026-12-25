import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { signOut } from '../api/auth'
import { api } from '../api/client'
import { t } from '../i18n'
import { Button, Icon } from './kit'
import { currentTheme, setTheme } from './theme'

/** The header of every screen: who is signed in, as the OpenID provider names them. Signing out
 *  needs neither their name nor the server. */
export function AccountHeader() {
  const me = useQuery({ queryKey: ['me'], queryFn: api.me, staleTime: Infinity })
  const shownName = me.data && (me.data.name || me.data.email)
  return (
    <header className="sticky top-0 z-20 h-(--header) border-b border-border bg-surface pt-[env(safe-area-inset-top)]">
      <div className="mx-auto flex h-full max-w-lg items-center gap-3 px-5">
        {me.data && shownName && (
          <>
            <span aria-hidden="true" className="flex size-9 shrink-0 items-center justify-center rounded-full bg-primary font-semibold text-on-primary">
              {[...shownName][0]?.toLocaleUpperCase('fr')}
            </span>
            <p className="min-w-0 leading-tight">
              <span className="block truncate font-semibold">{shownName}</span>
              {me.data.name && <span className="block truncate text-xs text-text-muted">{me.data.email}</span>}
            </p>
          </>
        )}
        <ThemeButton />
        <Button tone="quiet" className="shrink-0 text-sm" onClick={signOut}>{t.account.signOut}</Button>
      </div>
    </header>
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
    <button type="button" className="ml-auto grid size-11 shrink-0 place-items-center rounded-full text-text-muted active:bg-muted" aria-label={other === 'light' ? t.account.toLight : t.account.toDark} onClick={change}>
      <Icon name={other === 'light' ? 'sun' : 'moon'} size={20} />
    </button>
  )
}
