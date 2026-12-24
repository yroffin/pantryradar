import { useQuery } from '@tanstack/react-query'
import { signOut } from '../api/auth'
import { api } from '../api/client'
import { t } from '../i18n'
import { Button } from './kit'

/** The header of every screen: who is signed in, as the OpenID provider names them. Signing out
 *  needs neither their name nor the server. */
export function AccountHeader() {
  const me = useQuery({ queryKey: ['me'], queryFn: api.me, staleTime: Infinity })
  const shownName = me.data && (me.data.name || me.data.email)
  return (
    <header className="sticky top-0 z-20 h-(--header) border-b-3 border-cobalt bg-porcelain pt-[env(safe-area-inset-top)]">
      <div className="mx-auto flex h-full max-w-lg items-center gap-3 px-5">
        {me.data && shownName && (
          <>
            <span aria-hidden="true" className="flex size-9 shrink-0 items-center justify-center rounded-full bg-cobalt font-semibold text-white">
              {[...shownName][0]?.toLocaleUpperCase('fr')}
            </span>
            <p className="min-w-0 leading-tight">
              <span className="block truncate font-semibold">{shownName}</span>
              {me.data.name && <span className="block truncate text-xs text-slate">{me.data.email}</span>}
            </p>
          </>
        )}
        <Button tone="quiet" className="ml-auto shrink-0 text-sm" onClick={signOut}>{t.account.signOut}</Button>
      </div>
    </header>
  )
}
