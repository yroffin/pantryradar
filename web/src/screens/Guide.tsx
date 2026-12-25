import type { ReactNode } from 'react'
import type { Shelf } from '../api/client'
import { t } from '../i18n'
import { FamilySketch, RhythmSketch, SpendingSketch, TripsSketch } from '../ui/HabitsSketch'
import { Hierarchy } from '../ui/Hierarchy'
import { Jar } from '../ui/Jar'
import { ButtonLink, Column, Screen } from '../ui/kit'
import { Levelled, type Level } from '../ui/Level'
import { MapMoves, MapParts, MapZoom } from '../ui/MapSketch'
import { CollectSketch, InvalidateSketch, RailSketch, UploadSketch } from '../ui/ReceiptsSketch'
import { WayIn } from '../ui/Shop'
import { chip } from '../ui/ProductChoice'

const jar = (name: string, level: number, status: Shelf['status']): Shelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 },
  status, level, unitDays: 0, daysLeft: 0, lastPurchase: '', purchases: 0, onList: false, review: false,
})
const jars = [
  { shelf: jar('café', 0.7, 'ok'), text: t.guide.need.jars.ok },
  { shelf: jar('beurre', 0.15, 'low'), text: t.guide.need.jars.low },
  { shelf: jar('sel', 0, 'unknown'), text: t.guide.need.jars.unknown },
]

/** How the app works, for someone who did not build it. It asks nothing to the server. */
export function Guide() {
  const g = t.guide
  return (
    <Screen wide>
      <div className="contents lg:grid lg:grid-cols-[17rem_minmax(0,1fr)] lg:items-start lg:gap-x-12">
        <div className="contents lg:sticky lg:top-[calc(var(--header)+1.75rem)] lg:flex lg:flex-col lg:gap-6">
          <div className="flex flex-col gap-3">
            <h1>{g.title}</h1>
            <p className="text-text-muted">{g.intro}</p>
          </div>
          <ul className="flex flex-wrap gap-2">
            {[g.data, g.sort, g.need, g.list, g.habits, g.plan, g.admin].map((part) => <li key={part.id}><a href={`#${part.id}`} className={chip}>{part.short}</a></li>)}
          </ul>
        </div>

        <Column>
          <Part part={g.data}>
            <Beside><Hierarchy /><Terms terms={g.data.terms} levels={['aisle', 'family', 'product', 'label']} /></Beside>
          </Part>

          <Part part={g.sort} to="/ranger">
            <Steps steps={g.sort.steps} />
            <p className="max-w-prose">{g.sort.after}</p>
          </Part>

          <Part part={g.need} to="/revue">
            <ul className="grid max-w-lg grid-cols-3 gap-3">
              {jars.map(({ shelf, text }) => (
                <li key={shelf.item.id} className="flex flex-col items-center gap-2 text-center text-sm"><Jar shelf={shelf} size={64} />{text}</li>
              ))}
            </ul>
            <p className="max-w-prose">{g.need.rhythm}</p>
            <h3 className="font-semibold">{g.need.correct}</h3>
            <Terms terms={g.need.answers} />
          </Part>

          <Part part={g.list} to="/liste">
            <Steps steps={g.list.steps} />
            <p className="max-w-prose">{g.list.after}</p>
          </Part>

          <Part part={g.habits} to="/habitudes">
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.habits.tripsTitle}</h3>
                <p>{g.habits.tripsText}</p>
              </div>
              <TripsSketch />
            </Beside>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.habits.spendingTitle}</h3>
                <p>{g.habits.spendingText}</p>
              </div>
              <SpendingSketch />
            </Beside>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.habits.rhythmTitle}</h3>
                <p>{g.habits.rhythmText}</p>
              </div>
              <RhythmSketch />
            </Beside>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.habits.pageTitle}</h3>
                <p>{g.habits.pageText}</p>
              </div>
              <FamilySketch />
            </Beside>
          </Part>

          <Part part={g.plan} to="/plan">
            <div className="max-w-lg"><MapParts /></div>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.plan.zoomTitle}</h3>
                <p>{g.plan.zoomText}</p>
              </div>
              <MapZoom />
            </Beside>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.plan.movesTitle}</h3>
                <p>{g.plan.movesText}</p>
              </div>
              <MapMoves />
            </Beside>
            <h3 className="font-semibold">{g.plan.moreTitle}</h3>
            <Terms terms={g.plan.more} />
          </Part>

          <Part part={g.admin} to="/administration">
            <dl className="flex max-w-prose flex-col gap-3">
              {(['shop_mail', 'forwarded', 'upload'] as const).map((way) => (
                <div key={way} className="flex flex-col items-start gap-1.5">
                  <dt><WayIn way={way} /></dt>
                  <dd className="text-text-muted">{g.admin.ways[way]}</dd>
                </div>
              ))}
            </dl>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.admin.collectTitle}</h3>
                <p>{g.admin.collectText}</p>
              </div>
              <CollectSketch />
            </Beside>
            <p className="max-w-prose">{g.admin.after}</p>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.admin.uploadTitle}</h3>
                {g.admin.uploadTexts.map((text) => <p key={text}>{text}</p>)}
              </div>
              <UploadSketch />
            </Beside>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.admin.railTitle}</h3>
                <p>{g.admin.railText}</p>
              </div>
              <RailSketch />
            </Beside>
            <p className="max-w-prose">{g.admin.searchText}</p>
            <Beside>
              <div className="contents lg:flex lg:flex-col lg:gap-2">
                <h3 className="font-semibold">{g.admin.invalidateTitle}</h3>
                <p>{g.admin.invalidateText}</p>
              </div>
              <InvalidateSketch />
            </Beside>
            <p className="max-w-prose">{g.admin.resetText}</p>
          </Part>
        </Column>
      </div>
    </Screen>
  )
}

function Part({ part, to, children }: { part: { id: string; title: string; text: string; open?: string }; to?: string; children: ReactNode }) {
  return (
    <section id={part.id} aria-labelledby={`${part.id}-title`} className="flex flex-col gap-4 border-t border-border pt-6">
      <h2 id={`${part.id}-title`} className="text-xl">{part.title}</h2>
      <p className="max-w-prose">{part.text}</p>
      {children}
      {to && <ButtonLink tone="plain" to={to} className="self-start">{part.open}</ButtonLink>}
    </section>
  )
}

/** Two things side by side from 1024 px: what is told, and its drawing. */
function Beside({ children }: { children: ReactNode }) {
  return <div className="contents lg:grid lg:grid-cols-[repeat(2,minmax(0,32rem))] lg:items-start lg:gap-x-12">{children}</div>
}

/** `levels`: the level each term is, in the same order. */
function Terms({ terms, levels = [] }: { terms: { name: string; text: string }[]; levels?: Level[] }) {
  return (
    <dl className="flex max-w-prose flex-col gap-3">
      {terms.map(({ name, text }, i) => {
        const level = levels[i]
        return (
          <div key={name}>
            <dt className="font-semibold">{level ? <Levelled level={level}>{name}</Levelled> : name}</dt>
            <dd className="text-text-muted">{text}</dd>
          </div>
        )
      })}
    </dl>
  )
}

function Steps({ steps }: { steps: string[] }) {
  return (
    <ol className="flex max-w-prose flex-col gap-3">
      {steps.map((text, i) => (
        <li key={text} className="flex gap-3">
          <span aria-hidden="true" className="flex size-7 shrink-0 items-center justify-center rounded-full bg-primary text-sm font-semibold text-on-primary">{i + 1}</span>
          <span className="pt-0.5">{text}</span>
        </li>
      ))}
    </ol>
  )
}
