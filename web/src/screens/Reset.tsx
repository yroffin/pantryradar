import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '../api/client'
import { t } from '../i18n'
import { Button, ButtonLink, Problem } from '../ui/kit'

/** Forgets all that was sorted and arranged, once confirmed. */
export function Reset() {
  const [asking, setAsking] = useState(false)
  const reset = useMutation({ mutationFn: api.reset, onSuccess: () => setAsking(false) })
  const ask = () => {
    reset.reset()
    setAsking(true)
  }
  return (
    <section className="flex flex-col items-start gap-3">
      <h2>{t.reset.title}</h2>
      {asking ? (
        <ConfirmReset busy={reset.isPending} onConfirm={() => reset.mutate()} onCancel={() => setAsking(false)} />
      ) : (
        <>
          <p className="text-text-muted">{t.reset.text}</p>
          <Button tone="plain" onClick={ask}>{t.reset.start}</Button>
        </>
      )}
      <p role="status" className="font-semibold empty:hidden">{reset.isSuccess && !asking ? t.reset.done : ''}</p>
      {reset.isSuccess && !asking && <ButtonLink to="/ranger">{t.reset.sort}</ButtonLink>}
      <Problem show={reset.isError && asking} />
    </section>
  )
}

/** What goes and what stays. The keyboard starts on the button that changes nothing. */
export function ConfirmReset({ busy, onConfirm, onCancel }: { busy: boolean; onConfirm: () => void; onCancel: () => void }) {
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  const aisles = useQuery({ queryKey: ['aisles'], queryFn: api.aisles })
  return (
    <div role="group" aria-label={t.reset.question} className="flex w-full flex-col gap-3 rounded-card p-4 ring-1 ring-alert ring-inset">
      <p className="font-semibold">{t.reset.question}</p>
      {pantry.data && aisles.data && (
        <p>{t.reset.what(pantry.data.length, pantry.data.reduce((n, s) => n + s.products.length, 0), aisles.data.length)}</p>
      )}
      <ul className="list-disc pl-5">{t.reset.lost.map((text) => <li key={text}>{text}</li>)}</ul>
      <p className="font-semibold">{t.reset.kept}</p>
      <div className="grid grid-cols-2 gap-3">
        <Button autoFocus disabled={busy} onClick={onCancel}>{t.reset.cancel}</Button>
        <Button tone="plain" className="text-alert! ring-alert!" disabled={busy} onClick={onConfirm}>{t.reset.confirm}</Button>
      </div>
    </div>
  )
}
