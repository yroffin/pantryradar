import type { ReactNode } from 'react'
import { t } from '../i18n'

/** The levels of the hierarchy, from the widest. */
export type Level = 'aisle' | 'family' | 'product' | 'label'

// Shelves, a jar, a box, a tag.
const paths: Record<Level, string> = {
  aisle: 'M4 3v18M20 3v18M4 8h16M4 14h16M4 20h16',
  family: 'M8 3h8v3H8zM8 6c-2 1-3 2.5-3 4.5V19a2 2 0 002 2h10a2 2 0 002-2v-8.5c0-2-1-3.5-3-4.5M5 13h14',
  product: 'M4 8l3-5h10l3 5v13H4zM4 8h16M10 3v8h4V3',
  label: 'M3 4v7.5l9 9a1.5 1.5 0 002 0l6.5-6.5a1.5 1.5 0 000-2l-9-9H4a1 1 0 00-1 1zM7.5 7.5h.01',
}

/**
 * A title, a field or a name, after the icon of its level. The icon keeps to the first line.
 * `unsaid`: the text does not tell the level, so a hidden word does.
 */
export function Levelled({ level, size = 18, unsaid = false, className = '', textClass = '', children }: {
  level: Level; size?: number | string; unsaid?: boolean; className?: string; textClass?: string; children: ReactNode
}) {
  return (
    <span className={`inline-flex max-w-full min-w-0 items-start gap-[0.35em] align-top ${className}`}>
      <span className="flex h-[1lh] shrink-0 items-center text-primary">
        <svg data-icon={level} width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
          <path d={paths[level]} />
        </svg>
      </span>
      {unsaid && <span className="sr-only">{t.guide.levels[level]} </span>}
      <span className={`min-w-0 break-words ${textClass}`}>{children}</span>
    </span>
  )
}
