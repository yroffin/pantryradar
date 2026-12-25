import { useId } from 'react'
import type { Shelf } from '../api/client'

// What is in the jar: a colour per item, always the same. The level is the information.
const contents = [1, 2, 3, 4, 5].map((n) => `var(--color-jar-${n})`)

/** The colour of a family, in its jar and on the map. */
export const colourOf = (name: string) => {
  let sum = 0
  for (const letter of name) sum += letter.codePointAt(0) ?? 0
  return contents[sum % contents.length]
}

const glass = 'M14 26c-5 3-8 8-8 15v49c0 7 5 12 12 12h44c7 0 12-5 12-12V41c0-7-3-12-8-15z'
const top = 30
const bottom = 102

/** A jar filled up to the estimated stock. */
export function Jar({ shelf, size = 80 }: { shelf: Shelf; size?: number }) {
  const clip = useId()
  const unknown = shelf.status === 'unknown'
  const height = (bottom - top) * (unknown ? 0 : Math.max(shelf.level, 0.04))
  return (
    <svg width={size} height={(size * 106) / 80} viewBox="0 0 80 106" aria-hidden="true">
      <clipPath id={clip}>
        <path d={glass} />
      </clipPath>
      <path d={glass} fill="var(--color-surface)" />
      <g clipPath={`url(#${clip})`}>
        <rect x="0" y={bottom - height} width="80" height={height} fill={shelf.status === 'low' ? 'var(--color-alert)' : colourOf(shelf.item.name)} />
      </g>
      <path d={glass} fill="none" stroke="var(--color-primary)" strokeWidth="3" strokeDasharray={unknown ? '4 6' : undefined} />
      <rect x="13" y="12" width="54" height="14" rx="4" fill="var(--color-primary)" />
      <rect x="34" y="4" width="12" height="9" rx="4" fill="var(--color-primary)" />
    </svg>
  )
}

/** The same jar on the map, always full: the map does not tell the stock. */
export function FullJar({ colour, size }: { colour: string | undefined; size: number }) {
  return (
    <svg width={size} height={(size * 106) / 80} viewBox="0 0 80 106" aria-hidden="true">
      <path d={glass} fill={colour} stroke="var(--color-primary)" strokeWidth="3" />
      <rect x="13" y="12" width="54" height="14" rx="4" fill="var(--color-primary)" />
      <rect x="34" y="4" width="12" height="9" rx="4" fill="var(--color-primary)" />
    </svg>
  )
}
