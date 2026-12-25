import { useMutation, useQuery } from '@tanstack/react-query'
import { useState, type SyntheticEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { api, type Item, type Kind, type ProductInsight, type Signal } from '../api/client'
import { t } from '../i18n'
import { countedIn, hasCurve, lastYear, pricePoints, purchaseDays, today } from '../ui/history'
import { HistoryChart } from '../ui/HistoryChart'
import { Jar } from '../ui/Jar'
import { Levelled } from '../ui/Level'
import { BackLink, Button, Column, Columns, Failure, fieldClass, Loading, Problem, Screen } from '../ui/kit'
import { chip, ProductChoice } from '../ui/ProductChoice'
import { priceText, productShown, productToOrder } from './products'

export function ItemPage() {
  const { id = '' } = useParams()
  const insight = useQuery({ queryKey: ['insight', id], queryFn: () => api.insight(id) })
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  const [chosen, setChosen] = useState('')
  const signal = useMutation({
    mutationFn: async ({ kind, product }: { kind: Signal; product?: string | undefined }) => {
      await api.signal(id, kind)
      if (kind === 'ran_out') await api.add(id, product)
    },
  })
  if (insight.isPending) return <Loading />
  if (insight.isError) return <Screen wide><BackLink to="/habitudes" previous /><Failure retry={() => void insight.refetch()} /></Screen>
  const { shelf, trend, products, listed } = insight.data
  const jar = pantry.data?.find((s) => s.item.id === id)
  const toOrder = productToOrder(products, listed, chosen)
  return (
    <Screen wide>
      <BackLink to="/habitudes" previous />
      <Columns>
        <Column>
          <div className="flex items-end gap-5">
            <Jar shelf={shelf} size={92} />
            <div className="flex flex-col gap-2 pb-1">
              <p className="text-sm font-semibold text-text-muted"><Levelled level="family" size={16}>{t.item.level(jar && (jar.aisle || jar.department))}</Levelled></p>
              <h1>{shelf.item.name}</h1>
              <p className="text-text-muted">{shelf.unitDays > 0 ? t.item.rhythm(shelf.unitDays) : t.item.unknown}</p>
            </div>
          </div>
          {trend && <p className="font-semibold">{trend === 'faster' ? t.item.faster : t.item.slower}</p>}
          {toOrder && (
            <ProductChoice name="order" products={products} chosen={toOrder} choose={setChosen}>
              <legend className="mb-2 text-lg font-semibold"><Levelled level="product">{t.item.toOrder}</Levelled></legend>
            </ProductChoice>
          )}
          <div className="grid grid-cols-2 gap-3">
            <Button disabled={signal.isPending} onClick={() => signal.mutate({ kind: 'ran_out', product: toOrder })}>{t.item.ranOut}</Button>
            <Button tone="plain" disabled={signal.isPending} onClick={() => signal.mutate({ kind: 'bought_elsewhere' })}>{t.item.elsewhere}</Button>
          </div>
          <p role="status" className="-mt-3 text-text-muted empty:hidden">{signal.isSuccess ? t.item.saved : ''}</p>
          <Problem show={signal.isError} />
          <Edit key={JSON.stringify(shelf.item)} item={shelf.item} />
          {products.length > 0 && <Products products={products} />}
        </Column>
        <Column><History products={products} /></Column>
      </Columns>
    </Screen>
  )
}

/** The purchases and the price of one product at a time: two sizes or two brands do not compare. */
function History({ products }: { products: ProductInsight[] }) {
  const [chosen, setChosen] = useState('')
  const shown = productShown(products, chosen)
  if (!shown) return null
  return (
    <>
      {products.length > 1 ? (
        <ProductChoice name="shown" products={products} chosen={shown.id} choose={setChosen}>
          <legend className="mb-2 text-lg font-semibold"><Levelled level="product">{t.item.productShown}</Levelled></legend>
        </ProductChoice>
      ) : (
        <div>
          <h2><Levelled level="product" size={20}>{t.item.productShown}</Levelled></h2>
          <p className="text-text-muted">{shown.name}</p>
        </div>
      )}
      {/* Keyed: the day selected on a chart belongs to one product. */}
      <Purchases key={`purchases ${shown.id}`} product={shown} />
      <Prices key={`prices ${shown.id}`} product={shown} />
    </>
  )
}

function Purchases({ product }: { product: ProductInsight }) {
  const last = product.bought.at(-1)
  if (!last) return null
  const span = lastYear(today())
  const pack = countedIn(product)
  const days = purchaseDays(product.bought, span, pack)
  const total = t.item.purchasesTotal(days.length, days.reduce((sum, d) => sum + d.quantity, 0), pack)
  return (
    <section className="flex flex-col gap-3">
      <h2>{t.item.purchases}</h2>
      <p>{days.length > 0 ? total : t.item.noPurchase(last.on)}</p>
      {days.length > 0 && <HistoryChart kind="purchases" days={days} span={span} label={`${t.item.purchases} : ${total}`} />}
    </section>
  )
}

function Prices({ product }: { product: ProductInsight }) {
  const text = priceText(product)
  if (!text) return null
  return (
    <section className="flex flex-col gap-3">
      <h2>{t.item.price} {product.perKilo ? t.item.perKilo : ''}</h2>
      <p>{text}</p>
      {hasCurve(product.prices) && <HistoryChart kind="prices" points={pricePoints(product.prices, product.perKilo)} label={`${t.item.price} : ${text}`} />}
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
      <h2><Levelled level="product" size={20}>{t.item.products}</Levelled></h2>
      <p className="text-text-muted">{t.item.redoText}</p>
      <ul>
        {products.map((p) => (
          <li key={p.id} className="border-b border-border py-2">
            <div className="flex items-center justify-between gap-3">
              <span className="min-w-0 font-semibold break-words">{p.name}</span>
              {button(p.name, p.labels)}
            </div>
            <p className="text-sm text-text-muted"><Levelled level="label" size={14}>{t.item.labels}</Levelled></p>
            <ul className="pl-4 text-text-muted">
              {p.labels.map((l) => (
                <li key={l}>
                  <div className="flex items-center justify-between gap-3">
                    <span className="min-w-0 text-sm break-words">{l}</span>
                    {p.labels.length > 1 && button(l, [l])}
                  </div>
                  {p.sources.filter((s) => s.label === l).map((s) => (
                    <Link key={s.retailer} to={`/administration/tickets/${encodeURIComponent(s.number)}`} className="flex min-h-11 items-center text-sm underline decoration-border decoration-2 underline-offset-4">
                      {t.item.source(s)}
                    </Link>
                  ))}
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
        <Levelled level="family">{t.item.name}</Levelled>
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
