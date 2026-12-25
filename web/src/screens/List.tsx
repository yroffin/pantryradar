import { useMutation, useQuery } from '@tanstack/react-query'
import { AnimatePresence, motion } from 'motion/react'
import { useState, type SyntheticEvent } from 'react'
import { api } from '../api/client'
import { t } from '../i18n'
import { Button, Column, columnsClass, Failure, fieldClass, Icon, Loading, Problem, Screen } from '../ui/kit'

export function List() {
  const list = useQuery({ queryKey: ['list'], queryFn: api.list })
  const items = useQuery({ queryKey: ['items'], queryFn: api.items })
  const products = useQuery({ queryKey: ['products'], queryFn: api.products })
  const [name, setName] = useState('')
  const [copied, setCopied] = useState(false)
  const add = useMutation({ mutationFn: api.addByName, onSuccess: () => setName('') })
  const check = useMutation({ mutationFn: ({ id, done }: { id: string; done: boolean }) => api.check(id, done) })
  const remove = useMutation({ mutationFn: api.remove })
  if (list.isPending) return <Loading />
  if (list.isError) return <Screen wide><Failure retry={() => void list.refetch()} /></Screen>

  const left = list.data.filter((e) => !e.done)
  const submit = (event: SyntheticEvent) => {
    event.preventDefault()
    if (name.trim()) add.mutate(name)
  }
  const copy = async () => {
    await navigator.clipboard.writeText(left.map((e) => t.list.line(e.item.name, e.product)).join('\n'))
    setCopied(true)
  }
  return (
    <Screen wide>
      {/* The entries come before the hint for the keyboard, beside both for the eye. */}
      <div className="contents lg:grid lg:grid-cols-[minmax(0,30rem)_minmax(0,1fr)] lg:grid-rows-[auto_1fr] lg:gap-x-12 lg:gap-y-6">
        <Column>
          <h1>{t.list.title(left.length)}</h1>
          <form onSubmit={submit} className="flex gap-2">
            <input className={fieldClass} value={name} maxLength={60} onChange={(e) => setName(e.target.value)} placeholder={t.list.placeholder} aria-label={t.list.placeholder} list="items" enterKeyHint="done" autoComplete="off" />
            <datalist id="items">
              {[...new Set([...(items.data ?? []).map((i) => i.name), ...(products.data ?? []).map((p) => p.product)])].map((n) => <option key={n} value={n} />)}
            </datalist>
            <Button type="submit" disabled={add.isPending}>{t.list.add}</Button>
          </form>
          <Problem show={add.isError || check.isError || remove.isError} />
          {list.data.length === 0 && <p className="text-text-muted">{t.list.empty}</p>}
        </Column>
        {list.data.length > 0 && (
          <>
            <ul className={`border-t border-border lg:col-start-2 lg:row-span-2 lg:row-start-1 lg:content-start ${columnsClass}`}>
              <AnimatePresence initial={false}>
                {list.data.map(({ item, product, done }) => (
                  <motion.li key={item.id} layout="position" exit={{ opacity: 0 }} className="flex items-center border-b border-border">
                    <label className="flex min-h-14 flex-1 cursor-pointer items-center gap-4 text-lg">
                      <input type="checkbox" className="peer sr-only" checked={done} onChange={(e) => check.mutate({ id: item.id, done: e.target.checked })} />
                      <span className="grid size-7 place-items-center rounded-lg text-transparent ring-2 ring-primary ring-inset peer-checked:bg-primary peer-checked:text-on-primary peer-focus-visible:outline-3 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-primary">
                        <Icon name="check" size={18} />
                      </span>
                      <span className="min-w-0 py-2 leading-tight">
                        <span className={`block break-words ${done ? 'text-text-muted line-through' : 'font-semibold'}`}>{item.name}</span>
                        {product && product !== item.name && <span className="block text-base break-words text-text-muted">{product}</span>}
                      </span>
                    </label>
                    <button type="button" className="grid size-12 place-items-center text-text-muted" aria-label={t.list.remove(item.name)} onClick={() => remove.mutate(item.id)}>
                      <Icon name="close" size={18} />
                    </button>
                  </motion.li>
                ))}
              </AnimatePresence>
            </ul>
            <Column>
              <p className="text-text-muted">{t.list.hint}</p>
              {left.length > 0 && 'clipboard' in navigator && (
                <Button tone="plain" className="self-start" onClick={() => void copy()}>{copied ? t.list.copied : t.list.copy}</Button>
              )}
            </Column>
          </>
        )}
      </div>
    </Screen>
  )
}
