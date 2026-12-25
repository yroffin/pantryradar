import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { t } from '../i18n'
import { ConfirmReset, Reset } from './Reset'

const shown = (part: ReactElement, client = new QueryClient()) =>
  renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter>{part}</MemoryRouter></QueryClientProvider>)

describe('starting again from nothing', () => {
  it('asks first', () => {
    const html = shown(<Reset />)
    expect(html).toContain('>Réinitialiser<')
    expect(html).not.toContain(t.reset.confirm)
  })
  it('tells what goes, how much, and what stays', () => {
    const client = new QueryClient()
    client.setQueryData(['pantry'], [{ products: [{ id: 'a' }, { id: 'b' }] }, { products: [] }])
    client.setQueryData(['aisles'], [{ id: 'r' }])
    const html = shown(<ConfirmReset busy={false} onConfirm={() => {}} onCancel={() => {}} />, client)
    expect(html).toContain('2 familles, 2 produits et 1 rayon.')
    for (const text of [...t.reset.lost, t.reset.kept]) expect(html).toContain(text)
  })
  it('starts on the button that changes nothing', () => {
    const html = shown(<ConfirmReset busy={false} onConfirm={() => {}} onCancel={() => {}} />)
    expect(html.match(/<button[^>]*autofocus[^>]*>([^<]*)/i)?.[1]).toBe(t.reset.cancel)
  })
  it('waits for the answer', () => {
    expect(shown(<ConfirmReset busy onConfirm={() => {}} onCancel={() => {}} />).match(/disabled=""/g)).toHaveLength(2)
  })
})
