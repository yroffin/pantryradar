import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api, pb } from '../api/client'
import { about, department, duration, t } from '../i18n'
import { MonthBars } from '../ui/charts'
import { Button, Failure, Icon, Loading, Screen } from '../ui/kit'

export function Habits() {
  const overview = useQuery({ queryKey: ['overview'], queryFn: api.overview })
  const pantry = useQuery({ queryKey: ['pantry'], queryFn: api.pantry })
  if (overview.isPending) return <Loading />
  if (overview.isError) return <Screen><Failure retry={() => void overview.refetch()} /></Screen>
  const o = overview.data
  const most = o.departments[0]?.cents ?? 1
  const items = [...(pantry.data ?? [])].sort((a, b) => a.item.name.localeCompare(b.item.name, 'fr'))
  return (
    <Screen>
      <h1>{o.averageBasketCents > 0 ? t.habits.summary(o.tripsPerMonth, o.averageBasketCents) : t.habits.title}</h1>
      <p className="-mt-3 text-text-muted">{o.receipts > 0 ? t.habits.since(o.since, o.receipts) : t.habits.empty}</p>
      {o.receipts > 0 && (
        <section className="flex flex-col gap-3">
          <h2>{t.habits.months}</h2>
          <MonthBars months={o.months} />
        </section>
      )}
      {o.departments.length > 0 && (
        <section className="flex flex-col gap-3">
          <h2>{t.habits.departments}</h2>
          <ul className="flex flex-col gap-3">
            {o.departments.map((d) => (
              <li key={d.name}>
                <div className="flex justify-between gap-4"><span>{department(d.name)}</span><span className="font-semibold tabular-nums">{about(d.cents)}</span></div>
                <div className="mt-1 h-3 rounded-full bg-muted"><div className="h-full rounded-full bg-highlight" style={{ width: `${(d.cents / most) * 100}%` }} /></div>
              </li>
            ))}
          </ul>
        </section>
      )}
      {items.length > 0 && (
        <section>
          <h2>{t.habits.products}</h2>
          <ul>
            {items.map((s) => (
              <li key={s.item.id} className="border-b border-border">
                <Link to={`/habitudes/${s.item.id}`} className="flex min-h-13 items-center gap-3">
                  <span className="flex-1 font-semibold">{s.item.name}</span>
                  <span className="text-text-muted">{s.unitDays > 0 ? duration(s.unitDays) : ''}</span>
                  <Icon name="next" size={18} />
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
      <Button tone="quiet" className="self-start" onClick={() => pb.authStore.clear()}>{t.habits.logout}</Button>
    </Screen>
  )
}
