import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter, Route, Routes } from 'react-router'
import { afterEach, describe, expect, it } from 'vitest'
import { signOut } from '../api/auth'
import { pb, type Me } from '../api/client'
import { Tabs } from '../App'
import { AccountHeader } from './Account'

function shown(me?: Pick<Me, 'name' | 'email'>) {
  const client = new QueryClient()
  if (me) client.setQueryData(['me'], { ...me, canScan: false, scanMaxDays: 0 })
  return renderToStaticMarkup(<QueryClientProvider client={client}><AccountHeader /></QueryClientProvider>)
}

describe('account', () => {
  afterEach(() => pb.authStore.clear())

  it('shows the name and the email', () => {
    const html = shown({ name: 'élise', email: 'elise@example.com' })
    expect(html).toContain('>élise<')
    expect(html).toContain('>elise@example.com<')
    expect(html).toContain('>É<')
  })
  it('shows the email once when there is no name', () => {
    expect(shown({ name: '', email: 'ann@example.com' }).split('ann@example.com')).toHaveLength(2)
  })
  it('offers to sign out even when the server does not answer', () => {
    expect(shown()).toContain('Se déconnecter')
  })
  it('offers the light theme, the dark one being the default', () => {
    expect(shown()).toContain('aria-label="Passer au thème clair"')
  })
  it('stands above the screen, even while it waits for the network', () => {
    const html = renderToStaticMarkup(
      <QueryClientProvider client={new QueryClient()}>
        <MemoryRouter><Routes><Route element={<Tabs />}><Route path="*" element={<main />} /></Route></Routes></MemoryRouter>
      </QueryClientProvider>,
    )
    expect(html).toMatch(/<header.*Se déconnecter.*<\/header><main/)
  })
  it('forgets the session of this browser', () => {
    pb.authStore.save('token', null)
    signOut()
    expect(pb.authStore.token).toBe('')
  })
})
