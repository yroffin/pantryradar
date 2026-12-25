import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Component, lazy, Suspense, useEffect, useId, useMemo, useRef, useState, useSyncExternalStore, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router'
import { api, takenName, type Aisle, type PantryShelf } from '../api/client'
import { department, t } from '../i18n'
import { Button, Failure, fieldClass, Icon, Loading, Screen } from '../ui/kit'
import { Levelled, type Level } from '../ui/Level'
import { Stock } from './Stock'
import { chosenOf, groupsOf, noChoice, preview } from './stocking'
import { drawPlan, familiesOf, find, freePlace, type Piece, type Plan, type Target } from './plan'

// React Flow comes with this screen only (ADR 0021).
const StoreMap = lazy(() => import('../ui/StoreMap'))

/** One size for all the text beside the map, buttons and fields included; only the name of what is selected
 *  is larger. 16 px on a phone, where Safari zooms on a smaller field. */
const textClass = 'text-base lg:text-sm'
const field = `${fieldClass} font-normal lg:text-sm`

const wide = '(min-width: 1024px)'
/** Rearranging takes room: a phone only consults the map. */
const useWide = () => useSyncExternalStore(
  (changed) => {
    const query = window.matchMedia(wide)
    query.addEventListener('change', changed)
    return () => query.removeEventListener('change', changed)
  },
  () => window.matchMedia(wide).matches,
  () => true,
)

/** How many times wider than high the map is, beside its panel (320 px) and under the bars. By steps: the
 *  crates do not move at each pixel of a window being resized. */
const useRatio = () => useSyncExternalStore(
  (changed) => {
    window.addEventListener('resize', changed)
    return () => window.removeEventListener('resize', changed)
  },
  () => Math.max(1, Math.round(((window.innerWidth - 320) / Math.max(window.innerHeight - 118, 1)) * 4) / 4),
  () => 1,
)

/** A name to give before a move that creates something. */
interface Naming { level: Level; title: string; name: string; save: (name: string) => Promise<Done> }
/** What was done, and how to undo it. */
interface Done { text: string; undo?: () => Promise<unknown> }

export function StorePlan() {
  const client = useQueryClient()
  const isWide = useWide()
  const ratio = useRatio()
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  const aisles = useQuery({ queryKey: ['aisles'], queryFn: api.aisles })
  const proposal = useQuery({ queryKey: ['stock'], queryFn: api.stockProposal, enabled: isWide })
  const [opened, setOpened] = useState(false)
  const [choices, setChoices] = useState(noChoice)
  const stocking = opened && isWide && proposal.data !== undefined
  const accepted = useMemo(
    () => (stocking ? chosenOf(groupsOf(proposal.data, aisles.data ?? [], choices), choices) : null),
    [stocking, proposal.data, aisles.data, choices],
  )
  // While a proposal is shown, the map is the shop as it would be.
  const shown = useMemo(() => (accepted ? preview(aisles.data ?? [], pantry.data ?? [], accepted) : null), [accepted, aisles.data, pantry.data])
  const plan = useMemo(
    () => drawPlan(shown?.aisles ?? aisles.data ?? [], shown?.shelves ?? pantry.data ?? [], !isWide, ratio),
    [shown, aisles.data, pantry.data, isWide, ratio],
  )
  const title = useRef<HTMLHeadingElement>(null)
  const [chosen, setChosen] = useState<Piece | null>(null)
  const [look, setLook] = useState(0)
  // The crates took another shape: the view follows.
  const shape = useRef(ratio)
  useEffect(() => {
    if (shape.current !== ratio && isWide) setLook((n) => n + 1)
    shape.current = ratio
  }, [ratio, isWide])
  const [version, setVersion] = useState(0)
  const [naming, setNaming] = useState<Naming | null>(null)
  const [done, setDone] = useState<Done | null>(null)

  const write = useMutation({
    mutationFn: (action: () => Promise<Done>) => action(),
    onSuccess: (result) => {
      setNaming(null)
      setDone(result)
    },
    onError: () => {
      // Back to what the server holds.
      setVersion((v) => v + 1)
      void client.invalidateQueries()
    },
  })
  const run = (action: () => Promise<Done>, then?: () => void) => {
    setDone(null)
    write.mutate(action, { onSuccess: then })
  }
  const ask = (next: Naming) => {
    write.reset()
    setNaming(next)
  }

  if (pantry.isPending || aisles.isPending) return <Loading />
  if (pantry.isError || aisles.isError) {
    return <Screen><Failure retry={() => { void pantry.refetch(); void aisles.refetch() }} /></Screen>
  }

  // What was selected may be gone.
  const selected = chosen && find(plan, chosen) ? chosen : null

  const createAisle = (aisle: Omit<Aisle, 'id'>, families: PantryShelf[]): Promise<Done> => {
    const text = t.plan.aisleCreated(aisle.name)
    if (families.length === 0) {
      return api.createAisle(aisle).then(({ id }) => ({ text, undo: () => api.deleteAisle(id) }))
    }
    return api.place(families.map((f) => f.item.id), { aisle }).then(({ aisleId }) => ({
      text, undo: async () => {
        await putBack(families)
        await api.deleteAisle(aisleId)
      },
    }))
  }

  const move = (piece: Piece, target: Target) => {
    const found = find(plan, piece)
    if (!found) return
    if (piece.kind === 'product' && found.bay && found.lid) {
      const [{ shelf }, { product }] = [found.bay, found.lid]
      const undo = () => rejoin(product.id, shelf)
      if (target.kind === 'family') {
        const to = pantry.data.find((s) => s.item.id === target.itemId)?.item.name ?? ''
        run(() => api.moveProduct(product.id, { itemId: target.itemId }).then(() => ({ text: t.plan.moved(product.name, to), undo })))
      } else if (target.kind === 'newFamily') {
        ask({
          level: 'family', title: t.plan.nameFamily, name: product.family,
          save: (family) => api.moveProduct(product.id, { family, aisleId: target.aisleId }).then(() => ({ text: t.plan.moved(product.name, family), undo })),
        })
      }
      return
    }
    if (target.kind === 'place' && found.block.kind === 'aisle' && piece.kind === 'aisle') {
      const { aisle } = found.block
      run(() => api.updateAisle({ ...aisle, column: target.column, rank: target.rank })
        .then(() => ({ text: t.plan.aisleMoved(aisle.name), undo: () => api.updateAisle(aisle) })))
      return
    }
    const families = familiesOf(plan, piece)
    if (target.kind === 'aisle') {
      const to = aisles.data.find((a) => a.id === target.aisleId)?.name ?? ''
      run(() => api.place(families.map((f) => f.item.id), { aisleId: target.aisleId })
        .then(() => ({ text: t.plan.placed(families.map((f) => f.item.name), to), undo: () => putBack(families) })))
    } else if (target.kind === 'place') {
      ask({
        level: 'aisle', title: t.plan.nameAisle, name: (families[0]?.department ?? '').toLocaleLowerCase('fr'),
        save: (name) => createAisle({ name, column: target.column, rank: target.rank }, families),
      })
    }
  }

  /** Puts a product back in its former family, made again when the move had deleted it. */
  const rejoin = async (productId: string, shelf: PantryShelf) => {
    const families = await api.items()
    const to = families.some((i) => i.id === shelf.item.id)
      ? { itemId: shelf.item.id } : { family: shelf.item.name, aisleId: storedAisle(shelf) }
    await api.moveProduct(productId, to)
  }

  const show = (piece: Piece | null) => {
    setChosen(piece)
    setLook((n) => n + 1)
  }
  const openStock = () => {
    write.reset()
    setDone(null)
    setChoices(noChoice)
    setOpened(true)
    show(null)
  }
  const closeStock = () => {
    setOpened(false)
    show(null)
    // What had the keyboard is gone.
    title.current?.focus()
  }
  const stock = () => {
    if (!accepted) return
    const itemIds = accepted.flatMap((a) => a.itemIds)
    run(async () => {
      const { created } = await api.stock(accepted)
      return { text: t.stock.done(itemIds.length), undo: () => unstock(itemIds, created) }
    }, closeStock)
  }
  const waiting = proposal.data?.aisles.reduce((n, a) => n + a.families.length, 0) ?? 0
  // A name taken is told under its field.
  const failed = write.isError && !naming && takenName(write.error) === null

  return (
    <main className="flex h-[calc(100dvh-var(--header))] flex-col pb-[env(safe-area-inset-bottom)]">
      <div className="flex flex-wrap items-center gap-x-5 px-5 py-1">
        <h1 ref={title} tabIndex={-1} className="text-xl outline-none">{t.plan.title}</h1>
        <div className={`ml-auto flex gap-5 ${textClass}`}>
          {stocking && (
            <>
              <p className="self-center text-text-muted">{t.stock.preview}</p>
              <Button tone="quiet" disabled={write.isPending} onClick={() => { write.reset(); closeStock() }}>{t.stock.quit}</Button>
            </>
          )}
          {isWide && !stocking && (
            <>
              {proposal.data && waiting === 0 && <p id="nothing-to-stock" className="self-center text-text-muted">{t.stock.nothing(proposal.data.unknown.length)}</p>}
              {proposal.isError && (
                <>
                  <p role="alert" className="self-center text-alert">{t.stock.failed}</p>
                  <Button tone="quiet" onClick={() => void proposal.refetch()}>{t.retry}</Button>
                </>
              )}
              <Button tone="quiet" aria-describedby={waiting === 0 ? 'nothing-to-stock' : undefined} disabled={write.isPending || waiting === 0} onClick={openStock}>{t.stock.open(waiting)}</Button>
            </>
          )}
          {isWide && !stocking && (
            <Button tone="quiet" disabled={write.isPending} onClick={() => ask({ level: 'aisle', title: t.plan.nameAisle, name: '', save: (name) => createAisle({ name, ...freePlace(plan) }, []) })}>
              {t.plan.addAisle}
            </Button>
          )}
          <Button tone="quiet" onClick={() => show(null)}>{t.plan.seeAll}</Button>
        </div>
      </div>
      <div className="flex min-h-0 flex-1 flex-col border-t border-border lg:flex-row">
        <section aria-label={t.plan.title} className="min-h-0 min-w-0 flex-1">
          <MapBoundary>
            <Suspense fallback={<Loading />}>
              <StoreMap plan={plan} version={version} coming={shown?.coming} movable={isWide && !stocking && !write.isPending && !naming} selected={stocking ? null : selected} look={look} onSelect={setChosen} onDrop={move} />
            </Suspense>
          </MapBoundary>
        </section>
        <aside className={`${textClass} relative flex max-h-[42%] flex-col gap-4 overflow-y-auto border-t border-border bg-surface p-5 lg:max-h-none lg:w-80 lg:border-t-0 lg:border-l`}>
          <div role="status" className="flex items-center justify-between gap-3 rounded-2xl bg-muted px-4 py-2 empty:hidden">
            {done && (
              <>
                <span className="min-w-0 break-words">{done.text}</span>
                {done.undo && (
                  <Button tone="quiet" disabled={write.isPending} onClick={() => run(async () => { await done.undo?.(); return { text: t.plan.undone } })}>{t.plan.undo}</Button>
                )}
              </>
            )}
          </div>
          {stocking && (
            <Stock
              proposal={proposal.data} aisles={aisles.data} choices={choices} busy={write.isPending} error={write.error}
              onChange={(next) => { write.reset(); setChoices(next) }} onAccept={stock}
            />
          )}
          {!stocking && (
            <>
              <p role="alert" className="font-semibold text-alert empty:hidden">{failed ? t.plan.failed : ''}</p>
              <Picker plan={plan} selected={selected} onPick={show} />
              {!isWide && <p className="text-text-muted">{t.plan.readOnly}</p>}
              {selected ? (
                <Details
                  key={`${selected.kind}/${selected.id}`} plan={plan} aisles={aisles.data} shelves={pantry.data} piece={selected}
                  editable={isWide} busy={write.isPending} onMove={move} onWrite={run}
                />
              ) : (
                <p className="text-text-muted">{aisles.data.length === 0 && isWide ? t.plan.start : t.plan.pick}</p>
              )}
            </>
          )}
        </aside>
      </div>
      {naming && (
        <NameDialog
          naming={naming} busy={write.isPending} problem={write.isError ? refusal(write.error, pantry.data) : ''}
          onSave={(name) => run(() => naming.save(name))}
          onCancel={() => { write.reset(); setNaming(null); setVersion((v) => v + 1) }}
        />
      )}
    </main>
  )
}

const storedAisle = (shelf: PantryShelf) => (shelf.placed ? shelf.aisleId : '')

/** Puts families back where someone had placed them. They all come from one place. */
const putBack = (families: PantryShelf[]) => {
  const [first] = families
  return first ? api.place(families.map((f) => f.item.id), { aisleId: storedAisle(first) }) : Promise.resolve()
}

/** Sends families back to the reserve, then deletes the aisles made for them, unless someone put something else there. */
const unstock = async (itemIds: string[], created: string[]) => {
  await api.place(itemIds, { aisleId: '' })
  const used = new Set((await api.pantry()).filter((s) => s.placed).map((s) => s.aisleId))
  for (const id of created) if (!used.has(id)) await api.deleteAisle(id)
}

/** Why a name was refused, and where the one that has it stands. */
function refusal(error: unknown, shelves: PantryShelf[]): string {
  const name = takenName(error)
  if (name === null) return t.actionFailed
  const family = shelves.find((s) => s.item.name === name)
  return family ? t.plan.familyTaken(name, family.aisle) : t.plan.aisleTaken(name)
}

function NameDialog({ naming, busy, problem, onSave, onCancel }: { naming: Naming; busy: boolean; problem: string; onSave: (name: string) => void; onCancel: () => void }) {
  const dialog = useRef<HTMLDialogElement>(null)
  const [name, setName] = useState(naming.name)
  useEffect(() => dialog.current?.showModal(), [])
  const submit = (event: FormEvent) => {
    event.preventDefault()
    if (name.trim() && !busy) onSave(name.trim())
  }
  return (
    <dialog ref={dialog} onCancel={(event) => { event.preventDefault(); if (!busy) onCancel() }} className={`${textClass} m-auto w-96 max-w-[90vw] rounded-card bg-surface p-6 text-text backdrop:bg-shadow/50`}>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <label className="flex flex-col gap-2 font-semibold">
          <Levelled level={naming.level}>{naming.title}</Levelled>
          <input autoFocus value={name} maxLength={60} onChange={(e) => setName(e.target.value)} onFocus={(e) => e.target.select()} className={field} />
        </label>
        <p role="alert" className="text-alert empty:hidden">{problem}</p>
        <div className="flex justify-end gap-3">
          <Button tone="plain" disabled={busy} onClick={onCancel}>{t.plan.cancel}</Button>
          <Button type="submit" disabled={busy || !name.trim()}>{t.plan.create}</Button>
        </div>
      </form>
    </dialog>
  )
}

const keyOf = (piece: Piece) => `${piece.kind}/${piece.id}`

/** Every piece of the map, by its name: to find it, and to reach it with the keyboard. */
function Picker({ plan, selected, onPick }: { plan: Plan; selected: Piece | null; onPick: (piece: Piece | null) => void }) {
  const groups = useMemo(() => {
    const bays = plan.blocks.flatMap((b) => b.bays)
    const all: [string, Piece['kind'], { id: string; name: string }[]][] = [
      [t.plan.aisles, 'aisle', plan.blocks.flatMap((b) => (b.kind === 'aisle' ? [{ id: b.id, name: department(b.aisle.name) }] : []))],
      [t.plan.crates, 'crate', plan.blocks.flatMap((b) => (b.kind === 'crate' ? [{ id: b.id, name: department(b.department) }] : []))],
      [t.plan.families, 'family', bays.map((b) => b.shelf.item)],
      [t.plan.products, 'product', bays.flatMap((b) => b.lids.map((l) => l.product))],
    ]
    return all.map(([label, kind, pieces]) => ({ label, kind, pieces: [...pieces].sort((a, b) => a.name.localeCompare(b.name, 'fr')) }))
  }, [plan])
  const pick = (value: string) => {
    const at = value.indexOf('/')
    onPick(value === '' ? null : { kind: value.slice(0, at) as Piece['kind'], id: value.slice(at + 1) })
  }
  return (
    <label className="flex flex-col gap-1 font-semibold">
      {t.plan.find}
      <select value={selected ? keyOf(selected) : ''} onChange={(e) => pick(e.target.value)} className={field}>
        <option value="">{t.plan.nothing}</option>
        {groups.map((g) => g.pieces.length > 0 && (
          <optgroup key={g.kind} label={g.label}>
            {g.pieces.map((p) => <option key={p.id} value={keyOf({ kind: g.kind, id: p.id })}>{p.name}</option>)}
          </optgroup>
        ))}
      </select>
    </label>
  )
}

interface DetailsProps {
  plan: Plan
  aisles: Aisle[]
  shelves: PantryShelf[]
  piece: Piece
  editable: boolean
  busy: boolean
  onMove: (piece: Piece, target: Target) => void
  onWrite: (action: () => Promise<Done>) => void
}

/** What is selected, from the widest level down to it, and the moves of the map without dragging. */
export function Details({ plan, aisles, shelves, piece, editable, busy, onMove, onWrite }: DetailsProps) {
  const found = find(plan, piece)
  if (!found) return null
  const { block, bay, lid } = found
  const name = lid?.product.name ?? bay?.shelf.item.name ?? department(block.kind === 'aisle' ? block.aisle.name : block.department)
  // A crate is not an aisle yet.
  const level = piece.kind === 'crate' ? undefined : piece.kind
  const standsIn = block.kind === 'aisle' ? department(block.aisle.name) : t.plan.inReserve
  const others = aisles.filter((a) => a.id !== block.id)
  return (
    <div className="flex flex-col gap-4">
      <div>
        {bay && (
          <dl className="mb-1 text-text-muted">
            <div><dt className="inline-flex align-top"><Levelled level="aisle">{t.plan.aisle}</Levelled></dt> <dd className="inline text-text">{standsIn}</dd></div>
            {lid && <div><dt className="inline-flex align-top"><Levelled level="family">{t.plan.family}</Levelled></dt> <dd className="inline text-text">{bay.shelf.item.name}</dd></div>}
          </dl>
        )}
        <h2 className="break-words">{level ? <Levelled level={level} size={22} unsaid>{name}</Levelled> : name}</h2>
        {!bay && (
          <p className="mt-1 flex flex-wrap gap-x-4 text-text-muted">
            <Levelled level="family">{t.plan.count(block.bays.length)}</Levelled>
            <Levelled level="product">{t.plan.countProducts(block.bays.reduce((n, b) => n + b.lids.length, 0))}</Levelled>
          </p>
        )}
        {bay && (
          <Link to={`/habitudes/${bay.shelf.item.id}`} className="inline-flex min-h-11 items-center gap-1 font-semibold text-primary">
            {t.plan.open} <Icon name="next" size={18} />
          </Link>
        )}
      </div>
      {bay && lid && <Labels itemId={bay.shelf.item.id} productId={lid.product.id} />}
      {editable && piece.kind === 'product' && lid && (
        <>
          <Rename
            key={lid.product.name} level="product" label={t.plan.productName} hint={t.plan.productHint} current={lid.product.name} busy={busy} onWrite={onWrite}
            save={(name) => api.renameProduct(lid.product.id, name)} done={t.plan.productRenamed}
            refused={(name) => t.plan.productTaken(name, shelves.find((s) => s.products.some((p) => p.name === name))?.item.name ?? '')}
          />
          <Choice
            level="family" label={t.plan.toFamily} action={t.plan.move} busy={busy}
            options={shelves.filter((s) => s.item.id !== bay?.shelf.item.id).map((s) => s.item).sort((a, b) => a.name.localeCompare(b.name, 'fr'))}
            onChoose={(itemId) => onMove(piece, { kind: 'family', itemId })}
          />
          {aisles.length > 0 && (
            <Choice
              level="aisle" label={t.plan.toNewFamily} action={t.plan.createFamily} busy={busy} options={aisles.map((a) => ({ id: a.id, name: department(a.name) }))}
              onChoose={(aisleId) => onMove(piece, { kind: 'newFamily', aisleId })}
            />
          )}
        </>
      )}
      {editable && piece.kind === 'family' && bay && (
        <Rename
          key={bay.shelf.item.name} level="family" label={t.item.name} current={bay.shelf.item.name} busy={busy} onWrite={onWrite}
          save={(name) => api.updateItem({ ...bay.shelf.item, name })} done={t.plan.familyRenamed}
          refused={(name) => t.plan.familyTaken(name, shelves.find((s) => s.item.name === name)?.aisle ?? '')}
        />
      )}
      {editable && (piece.kind === 'family' || piece.kind === 'crate') && (
        <>
          {others.length > 0 && (
            <Choice
              level="aisle" label={t.plan.toAisle} action={t.plan.move} busy={busy} options={others.map((a) => ({ id: a.id, name: department(a.name) }))}
              onChoose={(aisleId) => onMove(piece, { kind: 'aisle', aisleId })}
            />
          )}
          <Button tone="plain" disabled={busy} onClick={() => onMove(piece, { kind: 'place', ...freePlace(plan) })}>{t.plan.toNewAisle}</Button>
        </>
      )}
      {editable && block.kind === 'aisle' && piece.kind === 'aisle' && (
        <AisleActions aisle={block.aisle} aisles={aisles} empty={block.bays.length === 0} busy={busy} onMove={(column, rank) => onMove(piece, { kind: 'place', column, rank })} onWrite={onWrite} />
      )}
    </div>
  )
}

function Choice({ level, label, action, options, busy, onChoose }: { level: Level; label: string; action: string; options: { id: string; name: string }[]; busy: boolean; onChoose: (id: string) => void }) {
  const [id, setId] = useState('')
  const valid = options.some((o) => o.id === id)
  return (
    <form className="flex flex-col gap-2" onSubmit={(e) => { e.preventDefault(); if (valid) onChoose(id) }}>
      <label className="flex flex-col gap-1 font-semibold">
        <Levelled level={level}>{label}</Levelled>
        <select value={valid ? id : ''} onChange={(e) => setId(e.target.value)} className={field}>
          <option value="">{t.plan.choose}</option>
          {options.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
        </select>
      </label>
      <Button type="submit" tone="plain" disabled={busy || !valid}>{action}</Button>
    </form>
  )
}

/** The names a product has on the receipts. The rest of the panel does not wait for them. */
function Labels({ itemId, productId }: { itemId: string; productId: string }) {
  const insight = useQuery({ queryKey: ['insight', itemId], queryFn: () => api.insight(itemId) })
  const labels = insight.data?.products.find((p) => p.id === productId)?.labels ?? []
  return (
    <section>
      <h3 className="text-[length:inherit] font-semibold"><Levelled level="label">{t.item.labels}</Levelled></h3>
      {insight.isPending && <p role="status" className="text-text-muted">{t.loading}</p>}
      {insight.isError && (
        <div role="alert" className="flex flex-col items-start">
          <p>{t.plan.labelsFailed}</p>
          <Button tone="quiet" onClick={() => void insight.refetch()}>{t.retry}</Button>
        </div>
      )}
      <ul className="text-text-muted empty:hidden">
        {labels.map((l) => <li key={l} className="break-words">{l}</li>)}
      </ul>
    </section>
  )
}

/** Names are kept in lower case: another case is no other name. */
function Rename({ level, label, hint, current, busy, save, done, refused, onWrite }: {
  level: Level; label: string; hint?: string; current: string; busy: boolean; save: (name: string) => Promise<unknown>; done: string
  /** Why a name that another one has is refused. */
  refused: (name: string) => string; onWrite: DetailsProps['onWrite']
}) {
  const [name, setName] = useState(current)
  const [taken, setTaken] = useState('')
  const hintId = useId()
  const wanted = name.trim()
  const submit = (event: FormEvent) => {
    event.preventDefault()
    setTaken('')
    onWrite(async () => {
      try {
        await save(wanted)
      } catch (error) {
        const other = takenName(error)
        if (other !== null) setTaken(refused(other))
        throw error
      }
      return { text: done }
    })
  }
  return (
    <form onSubmit={submit} className="flex flex-col gap-2">
      <label className="flex flex-col gap-1 font-semibold">
        <Levelled level={level}>{label}</Levelled>
        <input value={name} aria-describedby={hint ? hintId : undefined} maxLength={60} onChange={(e) => setName(e.target.value)} className={field} />
      </label>
      {hint && <p id={hintId} className="text-text-muted">{hint}</p>}
      <p role="alert" className="text-alert empty:hidden">{taken}</p>
      <Button type="submit" tone="plain" disabled={busy || !wanted || wanted.toLocaleLowerCase('fr') === current}>{t.plan.rename}</Button>
    </form>
  )
}

function AisleActions({ aisle, aisles, empty, busy, onMove, onWrite }: { aisle: Aisle; aisles: Aisle[]; empty: boolean; busy: boolean; onMove: (column: number, rank: number) => void; onWrite: DetailsProps['onWrite'] }) {
  const last = aisles.filter((a) => a.column === aisle.column).length - 1
  const steps = [
    { label: t.plan.left, off: aisle.column === 0, to: [aisle.column - 1, aisle.rank] },
    { label: t.plan.right, off: aisle.column >= 99, to: [aisle.column + 1, aisle.rank] },
    { label: t.plan.up, off: aisle.rank === 0, to: [aisle.column, aisle.rank - 1] },
    { label: t.plan.down, off: aisle.rank >= last, to: [aisle.column, aisle.rank + 1] },
  ] as const
  return (
    <>
      <Rename
        key={aisle.name} level="aisle" label={t.plan.aisleName} current={aisle.name} busy={busy} onWrite={onWrite}
        save={(name) => api.updateAisle({ ...aisle, name })} done={t.plan.renamed} refused={t.plan.aisleTaken}
      />
      <fieldset className="grid grid-cols-2 gap-2">
        <legend className="mb-1 font-semibold">{t.plan.moveAisle}</legend>
        {steps.map((s) => <Button key={s.label} tone="plain" disabled={busy || s.off} onClick={() => onMove(s.to[0], s.to[1])}>{s.label}</Button>)}
      </fieldset>
      {empty && (
        <Button tone="quiet" disabled={busy} onClick={() => onWrite(() => api.deleteAisle(aisle.id).then(() => ({ text: t.plan.aisleDeleted(aisle.name) })))}>{t.plan.deleteAisle}</Button>
      )}
    </>
  )
}

/** Without the drawing, after an update of the app for instance, the panel still works. */
class MapBoundary extends Component<{ children: ReactNode }, { failed: boolean }> {
  override state = { failed: false }
  static getDerivedStateFromError = () => ({ failed: true })
  override render() {
    return this.state.failed ? <p role="alert" className="p-5">{t.plan.mapFailed}</p> : this.props.children
  }
}
