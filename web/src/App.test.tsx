import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { Tabs } from './App'
import app from './App.tsx?raw'
import { t } from './i18n'
import { Administration } from './screens/Administration'

function shown(path: string, screen: ReactNode) {
  const client = new QueryClient()
  client.setQueryData(['me'], { name: '', email: 'ann@example.com', canScan: true, scanMaxDays: 0 })
  client.setQueryData(['scans'], [])
  return renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter initialEntries={[path]}>{screen}</MemoryRouter></QueryClientProvider>)
}

describe('the tab of the map', () => {
  it('stands just before Administration', () => {
    const links = [...shown('/', <Tabs />).matchAll(/href="([^"]*)"/g)].map((m) => m[1])
    expect(links).toEqual(['/', '/liste', '/habitudes', '/plan', '/administration'])
  })
  it('opens the map, and is the only one selected there', () => {
    expect(app).toContain('<Route path="plan" element={<StorePlan />} />')
    expect(shown('/plan', <Tabs />).match(/<a[^>]*aria-current="page"[^>]*>/g)).toEqual([expect.stringContaining('href="/plan"')])
  })
  it('replaces the link of Administration', () => {
    const html = shown('/administration', <Administration />)
    expect(html).toContain('href="/administration/tickets"')
    expect(html).not.toContain(t.plan.title)
  })
})
