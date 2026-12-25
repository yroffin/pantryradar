import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { Frame } from './App'
import app from './App.tsx?raw'

const sources = import.meta.glob('./**/*.tsx', { query: '?raw', import: 'default', eager: true }) as Record<string, string>

describe('the frame of the screens', () => {
  it('has one bar, at the top, and nothing at the bottom', () => {
    const html = renderToStaticMarkup(
      <QueryClientProvider client={new QueryClient()}><MemoryRouter><Frame /></MemoryRouter></QueryClientProvider>,
    )
    // React asks for the icon first.
    expect(html.replace(/^<link[^>]*>/, '')).toMatch(/^<div[^>]*><header class="sticky top-0.*<\/header><\/div>$/)
  })
  it('gives back the room of the old bar', () => {
    for (const [file, source] of Object.entries(sources)) {
      if (!file.includes('.test.')) expect(source, file).not.toContain('4.25rem')
    }
  })
  it('keeps every address', () => {
    const paths = [...app.matchAll(/<Route path="([^"]*)"/g)].map((m) => m[1])
    expect(paths).toEqual([
      '/auth/callback', 'revue', 'ranger', 'liste', 'habitudes', 'habitudes/:id', 'plan', 'guide', 'administration',
      'administration/collectes/:id', 'administration/fichiers', 'administration/tickets', 'administration/tickets/:number', '*', '*',
    ])
  })
})
