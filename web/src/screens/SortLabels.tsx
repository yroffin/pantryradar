import { useMutation, useQuery } from '@tanstack/react-query'
import { useState, type SyntheticEvent } from 'react'
import { api } from '../api/client'
import { t } from '../i18n'
import { BackLink, Button, ButtonLink, Failure, fieldClass, Loading, Problem, Screen } from '../ui/kit'

export function SortLabels() {
  const labels = useQuery({ queryKey: ['labels'], queryFn: api.labels })
  const items = useQuery({ queryKey: ['items'], queryFn: api.items })
  const [name, setName] = useState('')
  const sort = useMutation({
    mutationFn: async ({ label, as }: { label: string; as: string | null }) => {
      if (as === null) await api.ignore(label)
      else await api.assign(label, as)
    },
    onSuccess: () => setName(''),
  })
  if (labels.isPending) return <Loading />
  if (labels.isError) return <Screen><BackLink to="/" /><Failure retry={() => void labels.refetch()} /></Screen>
  const current = labels.data[0]
  if (!current) {
    return (
      <Screen>
        <BackLink to="/" />
        <h1>{t.sort.done}</h1>
        <ButtonLink to="/" className="self-start">{t.tabs.pantry}</ButtonLink>
      </Screen>
    )
  }
  const submit = (event: SyntheticEvent) => {
    event.preventDefault()
    if (name.trim()) sort.mutate({ label: current.label, as: name })
  }
  // Names already used in the house, close to what is typed: one tap instead of typing.
  const typed = name.trim().toLocaleLowerCase('fr')
  const close = typed ? (items.data ?? []).filter((i) => i.name.toLocaleLowerCase('fr').includes(typed)).slice(0, 4) : []
  return (
    <Screen>
      <BackLink to="/" />
      <div>
        <h1>{t.sort.title}</h1>
        <p className="mt-2 text-slate">{t.sort.text}</p>
      </div>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <div className="rounded-3xl bg-porcelain p-5 ring-3 ring-cobalt ring-inset">
          <p className="text-xl font-bold break-words">{current.label}</p>
          <p className="mt-1 text-slate">{t.sort.seen(current.count, current.department)}</p>
        </div>
        <input className={fieldClass} value={name} maxLength={60} onChange={(e) => setName(e.target.value)} placeholder={t.sort.placeholder} aria-label={t.item.name} enterKeyHint="done" autoComplete="off" />
        {close.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {close.map((i) => (
              <button key={i.id} type="button" className="min-h-11 rounded-full bg-butter px-4 font-semibold" onClick={() => sort.mutate({ label: current.label, as: i.name })}>{i.name}</button>
            ))}
          </div>
        )}
        <Problem show={sort.isError} />
        <div className="grid grid-cols-2 gap-3">
          <Button tone="plain" disabled={sort.isPending} onClick={() => sort.mutate({ label: current.label, as: null })}>{t.sort.ignore}</Button>
          <Button type="submit" disabled={sort.isPending || !name.trim()}>{t.sort.assign}</Button>
        </div>
      </form>
      <p className="text-slate">{t.sort.left(labels.data.length)}</p>
    </Screen>
  )
}
