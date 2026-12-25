import { useMutation, useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState, type SyntheticEvent } from 'react'
import { useNavigate } from 'react-router'
import { finishSignIn, signInDemo, signInMethods, signInWithProvider } from '../api/auth'
import type { Shelf } from '../api/client'
import { t } from '../i18n'
import { Jar } from '../ui/Jar'
import { Button, Failure, fieldClass, Loading, Page, Screen } from '../ui/kit'
import { replay } from '../ui/opening'
import { SignedOutBar } from '../ui/TopBar'

const sample = (name: string, level: number, status: Shelf['status']): Shelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 },
  status, level, unitDays: 0, daysLeft: 0, lastPurchase: '', purchases: 0, onList: false, review: false,
})

export function SignIn({ problem = '' }: { problem?: string }) {
  const methods = useQuery({ queryKey: ['methods'], queryFn: signInMethods })
  const sso = useMutation({ mutationFn: signInWithProvider })
  const demo = useMutation({ mutationFn: signInDemo, onSuccess: replay })
  const [password, setPassword] = useState('')
  const submit = (event: SyntheticEvent) => {
    event.preventDefault()
    demo.mutate(password)
  }
  return (
    <Page>
      <SignedOutBar signIn={methods.data?.sso && (() => sso.mutate())} busy={sso.isPending} />
      <Screen>
        <div className="mt-8 flex justify-around border-b-3 border-primary/50" aria-hidden="true">
          <Jar shelf={sample('Café', 0.75, 'ok')} size={84} />
          <Jar shelf={sample('Beurre', 0.12, 'low')} size={84} />
          <Jar shelf={sample('Lait', 0.5, 'ok')} size={84} />
        </div>
        <h1 className="text-4xl">{t.login.title}</h1>
        <p className="text-lg text-text-muted">{t.login.text}</p>
        <p role="alert" className="font-semibold text-alert empty:hidden">{problem || (sso.isError || demo.isError ? t.login.failed : '')}</p>
        {methods.isPending && <Loading />}
        {methods.isError && <Failure retry={() => void methods.refetch()} />}
        {methods.data?.sso && <Button disabled={sso.isPending} onClick={() => sso.mutate()}>{t.login.signIn}</Button>}
        {methods.data?.password && (
          <form onSubmit={submit} className="flex flex-col gap-3">
            <input className={fieldClass} type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder={t.login.demoPassword} aria-label={t.login.demoPassword} />
            <Button type="submit" disabled={demo.isPending}>{t.login.demo}</Button>
          </form>
        )}
      </Screen>
    </Page>
  )
}

export function Callback() {
  const navigate = useNavigate()
  const [problem, setProblem] = useState('')
  const started = useRef(false)
  useEffect(() => {
    if (started.current) return // a code works once, and React runs effects twice in development
    started.current = true
    void finishSignIn(new URLSearchParams(location.search)).then((result) => {
      if (result === 'ok') {
        replay()
        void navigate('/', { replace: true })
      } else setProblem(result === 'refused' ? t.login.refused : t.login.failed)
    })
  }, [navigate])
  if (problem) return <SignIn problem={problem} />
  return (
    <Page>
      <SignedOutBar />
      <p role="status" className="py-24 text-center text-text-muted">{t.login.pending}</p>
    </Page>
  )
}
