import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { t } from '../i18n'
import { Administration } from './Administration'

function shown(canScan: boolean, acceptWithoutDmarc: boolean, scans: unknown[] = []) {
  const client = new QueryClient()
  client.setQueryData(['me'], { email: '', name: '', canScan, scanMaxDays: 0, acceptWithoutDmarc })
  client.setQueryData(['scans'], scans)
  client.setQueryData(['imports'], { last: '', failed: [] })
  const html = renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter><Administration /></MemoryRouter></QueryClientProvider>)
  return { html, box: /<input type="checkbox"[^>]*>/.exec(html)?.[0] ?? '' }
}

describe('the button that collects', () => {
  const button = (html: string) => new RegExp(`<button[^>]*>${t.scans.start}`).exec(html)?.[0] ?? ''
  it('looks like the main action, after its option', () => {
    const { html, box } = shown(true, false)
    expect(button(html)).toContain('bg-primary')
    expect(button(html)).not.toContain('disabled=""')
    expect(html.indexOf(box)).toBeLessThan(html.indexOf(button(html)))
  })
  it('waits while a collection runs', () => {
    const running = { id: 's', status: 'running', origin: 'app', startedAt: '2026-12-25T10:00:00Z', ms: 0, steps: [] }
    expect(button(shown(true, false, [running]).html)).toContain('disabled=""')
  })
})

describe('the box that accepts mails without DMARC', () => {
  it('is free and not ticked, for the next collection only', () => {
    const { html, box } = shown(true, false)
    expect(box).not.toBe('')
    expect(box).not.toMatch(/checked|disabled/)
    expect(html).toContain(t.scans.withoutDmarcText)
  })
  it('is ticked and locked when the server accepts them already', () => {
    const { html, box } = shown(true, true)
    expect(box).toContain('checked=""')
    expect(box).toContain('disabled=""')
    expect(html).toContain(t.scans.withoutDmarcSet)
  })
  it('is not there without mailbox', () => { expect(shown(false, false).box).toBe('') })
})
