import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api, type Shelf } from '../api/client'
import { t } from '../i18n'
import { Jar } from '../ui/Jar'
import { Button, ButtonLink, Failure, Icon, Loading, Problem, Screen } from '../ui/kit'

export function Pantry() {
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  const labels = useQuery({ queryKey: ['labels'], queryFn: api.labels })
  if (pantry.isPending) return <Loading />
  if (pantry.isError) return <Screen><Failure retry={() => void pantry.refetch()} /></Screen>

  const shelves = pantry.data
  const toReview = shelves.filter((s) => s.review)
  const low = shelves.filter((s) => s.status === 'low' && !s.onList)
  const unsorted = labels.data?.length ?? 0
  const group = (...statuses: Shelf['status'][]) => shelves.filter((s) => statuses.includes(s.status))

  return (
    <Screen>
      <h1>
        {shelves.length === 0
          ? t.pantry.empty
          : low.length === 0
            ? t.pantry.allGood
            : t.pantry.missing(low.slice(0, 3).map((s) => s.item.name.toLocaleLowerCase('fr')), low.length - 3)}
      </h1>
      {shelves.length === 0 && <p className="max-w-prose text-slate">{t.pantry.emptyText}</p>}
      {(toReview.length > 0 || unsorted > 0) && (
        <div className="flex flex-col gap-3">
          {toReview.length > 0 && <ButtonLink to="/revue">{t.pantry.review(toReview.length)}</ButtonLink>}
          {unsorted > 0 && <ButtonLink to="/ranger" tone="plain">{t.pantry.sort(unsorted)}</ButtonLink>}
        </div>
      )}
      <Shelves shelves={group('low', 'ok')} />
      {group('unknown').length > 0 && (
        <section className="flex flex-col gap-4">
          <div>
            <h2>{t.pantry.other}</h2>
            <p className="text-slate">{t.pantry.otherText}</p>
          </div>
          <Shelves shelves={group('unknown')} />
        </section>
      )}
      {group('forgotten').length > 0 && (
        <section>
          <h2>{t.pantry.forgotten}</h2>
          <ul>
            {group('forgotten').map((s) => (
              <li key={s.item.id}>
                <Link to={`/habitudes/${s.item.id}`} className="flex min-h-12 items-center justify-between text-slate">
                  {s.item.name} <Icon name="next" size={18} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      <Scan />
    </Screen>
  )
}

function Shelves({ shelves }: { shelves: Shelf[] }) {
  // Three jars to a shelf, and a real board under them.
  const rows = Array.from({ length: Math.ceil(shelves.length / 3) }, (_, i) => shelves.slice(i * 3, i * 3 + 3))
  return (
    <div className="flex flex-col gap-7">
      {rows.map((row) => (
        <ul key={row[0]?.item.id} className="grid grid-cols-3">
          {row.map((s) => (
            <li key={s.item.id}>
              <Link to={`/habitudes/${s.item.id}`} className="group flex flex-col items-center text-center">
                <span className="flex w-full justify-center border-b-6 border-cobalt transition-transform">
                  <Jar shelf={s} />
                </span>
                <span className="mt-2 px-1 leading-tight font-semibold break-words hyphens-auto">{s.item.name}</span>
                <span className={`text-sm ${s.status === 'low' && !s.onList ? 'font-semibold text-tomato' : 'text-slate'}`}>{stock(s)}</span>
              </Link>
            </li>
          ))}
          {/* The board runs to the end of the shelf even when a jar is missing. */}
          {Array.from({ length: 3 - row.length }, (_, i) => (
            <li key={`gap-${i}`} aria-hidden="true" className="h-[112px] border-b-6 border-cobalt" />
          ))}
        </ul>
      ))}
    </div>
  )
}

function stock(s: Shelf): string {
  if (s.onList) return t.pantry.onList
  if (s.status === 'unknown') return ''
  if (s.item.kind === 'always') return t.pantry.toBuy
  return s.daysLeft <= 0 ? t.pantry.ranOut : t.pantry.left(s.daysLeft)
}

function Scan() {
  const me = useQuery({ queryKey: ['me'], queryFn: api.me, staleTime: Infinity })
  const imports = useQuery({ queryKey: ['imports'], queryFn: api.imports })
  const scan = useMutation({ mutationFn: api.scan })
  const failed = imports.data?.failed.length ?? 0
  if (!me.data?.canScan && failed === 0) return null
  return (
    <section className="flex flex-col items-start gap-2">
      {me.data?.canScan && (
        <Button tone="quiet" disabled={scan.isPending} onClick={() => scan.mutate()}>
          {scan.isPending ? t.pantry.scanning : t.pantry.scan}
        </Button>
      )}
      <p role="status" className="text-slate empty:hidden">{scan.data ? t.pantry.scanned(scan.data.imported) : ''}</p>
      <Problem show={scan.isError} />
      {failed > 0 && <p className="text-tomato">{t.pantry.failedMails(failed)}</p>}
    </section>
  )
}
