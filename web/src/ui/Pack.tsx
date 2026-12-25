const outline = { stroke: 'var(--color-primary)', strokeWidth: 3, strokeLinejoin: 'round' } as const

/** A product, as bought: a box in the colour of its family. The same for all, since a name does not tell
 *  the shape. A jar is a family, at home. */
export function Pack({ colour, size }: { colour: string | undefined; size: number }) {
  return (
    <svg width={size} height={(size * 106) / 80} viewBox="0 0 80 106" aria-hidden="true">
      <path d="M8 34L18 20H62L72 34V102H8Z" fill={colour} {...outline} />
      <path d="M8 34H72" {...outline} />
      <path d="M32 20h16l3 14v16H29V34Z" fill="var(--color-primary)" />
      <rect x="20" y="62" width="40" height="26" rx="4" fill="var(--color-surface)" />
    </svg>
  )
}
