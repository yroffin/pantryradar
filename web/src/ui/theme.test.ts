import { afterEach, describe, expect, it, vi } from 'vitest'
import page from '../../index.html?raw'
import styles from '../index.css?raw'
import theme from '../theme.css?raw'
import { currentTheme, setTheme } from './theme'

const names = (css: string) => [...css.matchAll(/(--color-[\w-]+):/g)].map((m) => m[1])
const [dark = '', light = ''] = theme.split(":root[data-theme='light']")
const sources = import.meta.glob('../**/*.{ts,tsx}', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

function browser() {
  const dataset: { theme?: string } = {}
  const kept = new Map<string, string>()
  const setAttribute = vi.fn()
  vi.stubGlobal('document', { documentElement: { dataset }, querySelector: () => ({ setAttribute }) })
  vi.stubGlobal('localStorage', { setItem: (k: string, v: string) => kept.set(k, v) })
  vi.stubGlobal('getComputedStyle', () => ({ getPropertyValue: () => ' #123456 ' }))
  return { dataset, kept, setAttribute }
}

describe('theme', () => {
  afterEach(() => vi.unstubAllGlobals())

  it('is dark by default', () => {
    browser()
    expect(currentTheme()).toBe('dark')
    expect(styles).toMatch(/html \{[^}]*color-scheme: dark/)
  })
  it('switches to light and back, remembers it and paints the browser bar', () => {
    const { dataset, kept, setAttribute } = browser()
    setTheme('light')
    expect(currentTheme()).toBe('light')
    expect(dataset.theme).toBe('light')
    expect(setAttribute).toHaveBeenCalledWith('content', '#123456')
    const key = /getItem\('([^']+)'\)/.exec(page)?.[1] ?? ''
    expect(kept.get(key)).toBe('light')
    setTheme('dark')
    expect(currentTheme()).toBe('dark')
    expect(kept.get(key)).toBe('dark')
  })
  it('gives both themes the same colours, but for the opening screen', () => {
    const shared = names(dark).filter((n) => n !== '--color-night' && n !== '--color-radar')
    expect(names(light).sort()).toEqual(shared.sort())
  })
  it('uses Roboto, served by the app', () => {
    expect(theme).toContain("@import '@fontsource-variable/roboto'")
    expect(theme).toMatch(/--font-sans: 'Roboto Variable'/)
  })
  it('keeps every colour in theme.css', () => {
    for (const [file, source] of Object.entries(sources)) {
      if (!file.includes('.test.')) expect(source, file).not.toMatch(/['"[]#[0-9a-f]{3,8}\b|rgba?\(|\b(?:bg|text|ring|border)-(?:white|black)\b/i)
    }
    // In a mask, black is not a colour: it is what shows.
    expect(styles.replaceAll(/#000\b|#0000\b/g, '')).not.toMatch(/#[0-9a-f]{3,8}\b|rgba?\(/i)
    expect(page).not.toMatch(/content="#/)
  })
})
