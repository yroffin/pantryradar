import { useMutation, useQuery } from '@tanstack/react-query'
import { useState, type SyntheticEvent } from 'react'
import { useNavigate, useParams } from 'react-router'
import { api, type Item, type Kind, type ProductInsight, type Signal } from '../api/client'
import { plural, t } from '../i18n'
import { PriceLine, Timeline } from '../ui/charts'
import { Jar } from '../ui/Jar'
import { BackLink, Button, Failure, fieldClass, Loading, Problem, Screen } from '../ui/kit'

export function ItemPage() {
  const { id = '' } = useParams()
  const insight = useQuery({ queryKey: ['insight', id], queryFn: () => api.insight(id) })
  const signal = useMutation({
    mutationFn: async (kind: Signal) => {
      await api.signal(id, kind)
      if (kind === 'ran_out') await api.add(id)
    },
  })
  if (insight.isPending) return <Loading />
  if (insight.isError) return <Screen><BackLink to="/habitudes" /><Failure retry={() => void insight.refetch()} /></Screen>
  const { shelf, trend, bought, products } = insight.data
  return (
    <Screen>
      <BackLink to="/" />
      <div className="flex items-end gap-5">
        <Jar shelf={shelf} size={92} />
        <div className="flex flex-col gap-2 pb-1">
          <h1>{shelf.item.name}</h1>
          <p className="text-slate">{shelf.unitDays > 0 ? t.item.rhythm(shelf.unitDays) : t.item.unknown}</p>
        </div>
      </div>
      {trend && <p className="font-semibold">{trend === 'faster' ? t.item.faster : t.item.slower}</p>}
      <div className="grid grid-cols-2 gap-3">
        <Button disabled={signal.isPending} onClick={() => signal.mutate('ran_out')}>{t.item.ranOut}</Button>
        <Button tone="plain" disabled={signal.isPending} onClick={() => signal.mutate('bought_elsewhere')}>{t.item.elsewhere}</Button>
      </div>
      <p role="status" className="-mt-3 text-slate empty:hidden">{signal.isSuccess ? t.item.saved : ''}</p>
      <Problem show={signal.isError} />
      {bought.length > 0 && (
        <section className="flex flex-col gap-3">
          <h2>{t.item.purchases}</h2>
          <Timeline bought={bought} label={plural(bought.length, 'achat', 'achats')} />
        </section>
      )}
      <Prices products={products} />
      <Edit key={JSON.stringify(shelf.item)} item={shelf.item} />
      {products.length > 0 && <Products products={products} />}
    </Screen>
  )
}

const chip = 'flex min-h-11 items-center rounded-full px-4 ring-2 ring-mist ring-inset peer-checked:bg-butter peer-checked:font-semibold peer-checked:ring-cobalt peer-focus-visible:outline-3 peer-focus-visible:outline-cobalt'

/** The price of one product at a time: two sizes or two brands do not compare. */
function Prices({ products }: { products: ProductInsight[] }) {
  const [chosen, setChosen] = useState('')
  const changes = products.flatMap((p) => {
    const [first, last] = [p.prices[0], p.prices.at(-1)]
    return first && last && first !== last ? [{ ...p, text: t.item.priceChange(first.cents, last.cents, first.on) }] : []
  })
  const shown = changes.find((p) => p.id === chosen) ?? changes[0]
  if (!shown) return null
  return (
    <section className="flex flex-col gap-3">
      <h2>{t.item.price} {shown.perKilo ? t.item.perKilo : ''}</h2>
      {changes.length > 1 ? (
        <fieldset>
          <legend className="sr-only">{t.item.productPrice}</legend>
          <div className="flex flex-wrap gap-2">
            {changes.map((p) => (
              <label key={p.id} className="cursor-pointer">
                <input type="radio" name="price" className="peer sr-only" checked={p.id === shown.id} onChange={() => setChosen(p.id)} />
                <span className={chip}>{p.name}</span>
              </label>
            ))}
          </div>
        </fieldset>
      ) : (
        <p className="text-slate">{shown.name}</p>
      )}
      <p>{shown.text}</p>
      <PriceLine prices={shown.prices} label={shown.text} />
    </section>
  )
}

function Products({ products }: { products: ProductInsight[] }) {
  const navigate = useNavigate()
  const redo = useMutation({
    mutationFn: async (labels: string[]) => {
      await api.forget(labels)
      // Before the queries refresh: the family of this page may be gone.
      void navigate(`/ranger?libelle=${encodeURIComponent(labels[0] ?? '')}`)
    },
  })
  const button = (name: string, labels: string[]) => (
    <Button tone="quiet" className="shrink-0" disabled={redo.isPending} aria-label={t.sort.redoLabel(name)} onClick={() => redo.mutate(labels)}>{t.sort.redo}</Button>
  )
  return (
    <section className="flex flex-col gap-2">
      <h2>{t.item.products}</h2>
      <p className="text-slate">{t.item.redoText}</p>
      <ul>
        {products.map((p) => (
          <li key={p.id} className="border-b border-mist py-2">
            <div className="flex items-center justify-between gap-3">
              <span className="min-w-0 font-semibold break-words">{p.name}</span>
              {button(p.name, p.labels)}
            </div>
            <ul className="text-slate">
              {p.labels.map((l) => (
                <li key={l} className="flex items-center justify-between gap-3">
                  <span className="min-w-0 text-sm break-words">{l}</span>
                  {p.labels.length > 1 && button(l, [l])}
                </li>
              ))}
            </ul>
          </li>
        ))}
      </ul>
      <Problem show={redo.isError} />
    </section>
  )
}

function Edit({ item }: { item: Item }) {
  const [draft, setDraft] = useState(item)
  const save = useMutation({ mutationFn: api.updateItem })
  const changed = JSON.stringify(draft) !== JSON.stringify(item)
  const submit = (event: SyntheticEvent) => {
    event.preventDefault()
    save.mutate(draft)
  }
  return (
    <form onSubmit={submit} className="flex flex-col gap-4">
      <fieldset>
        <legend className="mb-2 text-lg font-semibold">{t.item.kind}</legend>
        <div className="flex flex-wrap gap-2">
          {(Object.keys(t.item.kinds) as Kind[]).map((kind) => (
            <label key={kind} className="cursor-pointer">
              <input type="radio" name="kind" className="peer sr-only" checked={draft.kind === kind} onChange={() => setDraft({ ...draft, kind })} />
              <span className={chip}>{t.item.kinds[kind]}</span>
            </label>
          ))}
        </div>
      </fieldset>
      <label className="flex flex-col gap-1">
        {t.item.name}
        <input className={fieldClass} required maxLength={60} value={draft.name} onChange={(e) => setDraft({ ...draft, name: e.target.value })} />
      </label>
      <label className="flex flex-col gap-1">
        {t.item.manualDays}
        <input className={fieldClass} type="number" inputMode="numeric" min={0} max={730} value={draft.manualDays || ''} onChange={(e) => setDraft({ ...draft, manualDays: Number(e.target.value) })} />
      </label>
      <Problem show={save.isError} />
      {changed && <Button type="submit" className="self-start" disabled={save.isPending}>{t.item.save}</Button>}
    </form>
  )
}
