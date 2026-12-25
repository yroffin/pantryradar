import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api } from '../api/client'
import { every, t } from '../i18n'
import { MonthBars } from '../ui/charts'
import { Levelled } from '../ui/Level'
import { columnsClass, Failure, Icon, Loading, Screen } from '../ui/kit'
import { Spending } from './Spending'

export function Habits() {
  const overview = useQuery({ queryKey: ['overview'], queryFn: api.overview })
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  if (overview.isPending) return <Loading />
  if (overview.isError) return <Screen wide><Failure retry={() => void overview.refetch()} /></Screen>
  const o = overview.data
  const items = [...(pantry.data ?? [])].sort((a, b) => a.item.name.localeCompare(b.item.name, 'fr'))
  return (
    <Screen wide>
      <h1>{o.averageBasketCents > 0 ? t.habits.summary(o.tripsPerMonth, o.averageBasketCents) : t.habits.title}</h1>
      <p className="-mt-3 text-text-muted">{o.receipts > 0 ? t.habits.since(o.since, o.receipts) : t.habits.empty}</p>
      <div className="contents lg:grid lg:grid-cols-2 lg:items-start lg:gap-x-12">
        {o.receipts > 0 && (
          <section className="flex flex-col gap-3">
            <h2>{t.habits.months}</h2>
            <MonthBars months={o.months} />
          </section>
        )}
        {o.spending.places.length > 0 && <Spending cents={o.spending.cents} places={o.spending.places} />}
      </div>
      {items.length > 0 && (
        <section>
          <h2><Levelled level="family" size={20}>{t.habits.families}</Levelled></h2>
          <ul className={columnsClass}>
            {items.map((s) => (
              <li key={s.item.id} className="border-b border-border">
                <Link to={`/habitudes/${s.item.id}`} className="flex min-h-13 items-center gap-3">
                  <span className="flex-1 font-semibold">{s.item.name}</span>
                  <span className="text-right text-text-muted">{s.unitDays > 0 ? every(s.unitDays) : ''}</span>
                  <Icon name="next" size={18} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </Screen>
  )
}
