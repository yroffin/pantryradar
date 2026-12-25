import { Levelled, type Level } from './Level'

// What the drawings of the guide share: numbers on a drawing, and the legend that explains them.

const disc = 'flex size-6 shrink-0 items-center justify-center rounded-full bg-primary text-xs font-bold text-on-primary'

/** On the corner of what holds it, which must be `relative`. */
export function Mark({ n }: { n: number }) {
  return <span className={`absolute -top-2.5 -right-1.5 z-1 ${disc}`}>{n}</span>
}

/** `levels`: the level each part is, if any, in the same order. */
export function Legend({ parts, levels = [] }: { parts: { name: string; text: string }[]; levels?: (Level | undefined)[] }) {
  return (
    <figcaption>
      <ol className="flex flex-col gap-2">
        {parts.map(({ name, text }, i) => {
          const level = levels[i]
          return (
            <li key={name} className="flex gap-3">
              <span aria-hidden="true" className={disc}>{i + 1}</span>
              <span>
                <span className="font-semibold">{level ? <Levelled level={level} size={16}>{name}</Levelled> : name}</span> <span className="text-text-muted">{text}</span>
              </span>
            </li>
          )
        })}
      </ol>
    </figcaption>
  )
}
