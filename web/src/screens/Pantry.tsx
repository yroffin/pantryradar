import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api, type PantryShelf, type Shelf } from '../api/client'
import { department, t } from '../i18n'
import { Jar } from '../ui/Jar'
import { Levelled } from '../ui/Level'
import { ProductsTip } from '../ui/ProductsTip'
import { ButtonLink, cardClass, columnsClass, Failure, Icon, Loading, Screen } from '../ui/kit'
import { byDepartment } from './departments'

export function Pantry() {
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  const labels = useQuery({ queryKey: ['labels'], queryFn: api.labels })
  if (pantry.isPending) return <Loading />
  if (pantry.isError) return <Screen wide><Failure retry={() => void pantry.refetch()} /></Screen>

  const shelves = pantry.data
  const toReview = shelves.filter((s) => s.review)
  const low = shelves.filter((s) => s.status === 'low' && !s.onList)
  const unsorted = labels.data?.length ?? 0
  const forgotten = shelves.filter((s) => s.status === 'forgotten')

  return (
    <Screen wide>
      <div className="contents lg:flex lg:items-center lg:justify-between lg:gap-8">
        <h1>
          {shelves.length === 0
            ? t.pantry.empty
            : low.length === 0
              ? t.pantry.allGood
              : <>{t.pantry.missingLead} <span className="text-primary">{t.pantry.missing(low.slice(0, 3).map((s) => s.item.name.toLocaleLowerCase('fr')), low.length - 3)}</span></>}
        </h1>
        {shelves.length === 0 && <p className="max-w-prose text-text-muted">{t.pantry.emptyText}</p>}
        {(toReview.length > 0 || unsorted > 0) && (
          <div className="flex flex-col gap-3 lg:shrink-0 lg:flex-row">
            {toReview.length > 0 && <ButtonLink to="/revue">{t.pantry.review(toReview.length)}</ButtonLink>}
            {unsorted > 0 && <ButtonLink to="/ranger" tone="plain">{t.pantry.sort(unsorted)}</ButtonLink>}
          </div>
        )}
      </div>
      <div className="contents lg:grid lg:grid-cols-[repeat(auto-fill,minmax(16rem,1fr))] lg:gap-6">
        {byDepartment(shelves).map((d) => (
          <section key={d.name} className={`${cardClass} flex flex-col gap-4 px-3 py-4`}>
            <h2 className="break-words">{d.name === '' ? t.pantry.noDepartment : <Levelled level="aisle" size={20} unsaid>{department(d.name)}</Levelled>}</h2>
            <Shelves shelves={d.shelves} />
          </section>
        ))}
      </div>
      {forgotten.length > 0 && (
        <section>
          <h2>{t.pantry.forgotten}</h2>
          <ul className={columnsClass}>
            {forgotten.map((s) => (
              <li key={s.item.id}>
                <Link to={`/habitudes/${s.item.id}`} className="flex min-h-12 items-center justify-between text-text-muted">
                  {s.item.name} <Icon name="next" size={18} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      <UnreadableMails />
    </Screen>
  )
}

function Shelves({ shelves }: { shelves: PantryShelf[] }) {
  // Three jars to a shelf, and a real board under them. Jars are 80 px wide, 56 from 1024 px: the gaps follow.
  const rows = Array.from({ length: Math.ceil(shelves.length / 3) }, (_, i) => shelves.slice(i * 3, i * 3 + 3))
  return (
    <div className="flex flex-col gap-7">
      {rows.map((row) => (
        <ul key={row[0]?.item.id} className="grid grid-cols-3">
          {row.map((s) => (
            <li key={s.item.id} className="relative">
              <Link to={`/habitudes/${s.item.id}`} className="group flex flex-col items-center text-center">
                <span className="flex w-full justify-center border-b-3 border-primary/50 transition-transform lg:[&_svg]:h-auto lg:[&_svg]:w-14">
                  <Jar shelf={s} />
                </span>
                <span className="mt-2 px-1 leading-tight font-semibold break-words hyphens-auto">{s.item.name}</span>
                <span className={`text-sm ${s.status === 'low' && !s.onList ? 'font-semibold text-alert' : 'text-text-muted'}`}>{stock(s)}</span>
              </Link>
              {/* Beside the link: a button inside it would not be valid. */}
              {s.products.length > 0 && <ProductsTip family={s.item.name} products={s.products} />}
            </li>
          ))}
          {/* The board runs to the end of the shelf even when a jar is missing. */}
          {Array.from({ length: 3 - row.length }, (_, i) => (
            <li key={`gap-${i}`} aria-hidden="true" className="h-[109px] border-b-3 border-primary/50 lg:h-[77.2px]" />
          ))}
        </ul>
      ))}
    </div>
  )
}

function stock(s: Shelf): string {
  if (s.onList) return t.pantry.onList
  if (s.status === 'unknown') return t.pantry.noRhythm
  if (s.item.kind === 'always') return t.pantry.toBuy
  return s.daysLeft <= 0 ? t.pantry.ranOut : t.pantry.left(s.daysLeft)
}

/** A change of format by the shop must show, even to who never opens Administration. */
function UnreadableMails() {
  const imports = useQuery({ queryKey: ['imports'], queryFn: api.imports })
  const failed = imports.data?.failed.length ?? 0
  if (failed === 0) return null
  return (
    <Link to="/administration" className="flex min-h-12 items-center justify-between text-alert">
      {t.scans.unreadableMails(failed)} <Icon name="next" size={18} />
    </Link>
  )
}
