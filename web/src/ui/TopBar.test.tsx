import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { signOut } from '../api/auth'
import { pb, type Me } from '../api/client'
import { Callback, SignIn } from '../screens/SignIn'
import { SignedInBar } from './TopBar'

function render(screen: ReactNode, path: string, data: Record<string, unknown>) {
  const client = new QueryClient()
  for (const [key, value] of Object.entries(data)) client.setQueryData([key], value)
  return renderToStaticMarkup(<QueryClientProvider client={client}><MemoryRouter initialEntries={[path]}>{screen}</MemoryRouter></QueryClientProvider>)
}
const signedIn = (path = '/', me?: Pick<Me, 'name' | 'email'>) =>
  render(<SignedInBar />, path, me ? { me: { ...me, canScan: false, forwardTo: '', scanMaxDays: 0, acceptWithoutDmarc: false } } : {})
/** The menu is there twice, one hidden by the width of the window: in the bar, then in the panel. */
const menus = (html: string) => html.match(/<nav.*?<\/nav>/g) ?? []
const links = (html: string) => [...html.matchAll(/href="([^"]*)"/g)].map((m) => m[1])
const selected = (html: string) => links((html.match(/<a[^>]*aria-current="page"[^>]*>/g) ?? []).join(''))

describe('the menu', () => {
  const all = ['/', '/liste', '/habitudes', '/plan', '/administration', '/administration/tickets', '/guide']

  it('follows the icon and the title, in the order asked', () => {
    const html = signedIn()
    expect(html).toMatch(/src="\/icon\.svg".*Pantry Radar.*<nav/)
    expect(menus(html).map(links)).toEqual([all, all])
  })
  it('names the two entries of Administration', () => {
    for (const menu of menus(signedIn())) expect(menu).toMatch(/Administration.*>Sources de données<.*>Tous les tickets</)
  })
  it('folds Administration in the bar, and the whole menu on a phone', () => {
    const html = signedIn()
    const targets = [...html.matchAll(/popoverTarget="([^"]*)"/gi)].map((m) => m[1])
    const popovers = [...html.matchAll(/<div id="([^"]*)" popover="auto"/g)].map((m) => m[1])
    expect(targets).toHaveLength(2)
    expect(popovers).toEqual(targets)
    expect(html).toContain('aria-label="Menu"')
  })
  it.each([
    ['/', '/'],
    ['/liste', '/liste'],
    ['/habitudes/i1', '/habitudes'],
    ['/plan', '/plan'],
    ['/guide', '/guide'],
    ['/administration', '/administration'],
    ['/administration/collectes/s1', '/administration'],
    ['/administration/fichiers', '/administration'],
    ['/administration/tickets', '/administration/tickets'],
    ['/administration/tickets/r-1', '/administration/tickets'],
  ])('on %s, marks %s only', (path, entry) => {
    const html = signedIn(path)
    expect(menus(html).map(selected)).toEqual([[entry], [entry]])
    expect(html.includes('aria-current="true"')).toBe(path.startsWith('/administration'))
  })
})

describe('the version', () => {
  afterEach(() => vi.unstubAllEnvs())

  it('follows the title, signed in or not', () => {
    vi.stubEnv('VITE_APP_VERSION', '1.4.2')
    expect(signedIn()).toMatch(/Pantry Radar<\/p><p[^>]*>v1\.4\.2<.*<nav/)
    expect(render(<SignIn />, '/', {})).toMatch(/Pantry Radar<\/p><p[^>]*>v1\.4\.2</)
  })
  it('says dev when the build was not given one', () => {
    vi.stubEnv('VITE_APP_VERSION', '')
    expect(signedIn()).toMatch(/Pantry Radar<\/p><p[^>]*>dev</)
  })
})

describe('the account', () => {
  afterEach(() => pb.authStore.clear())

  it('shows the name and the email', () => {
    const html = signedIn('/', { name: 'élise', email: 'elise@example.com' })
    expect(html).toContain('>élise<')
    expect(html).toContain('>elise@example.com<')
    expect(html).toContain('>É<')
  })
  it('shows the email alone when there is no name', () => {
    // Once in the bar, once in the panel.
    expect(signedIn('/', { name: '', email: 'ann@example.com' }).split('ann@example.com')).toHaveLength(3)
  })
  it('offers to sign out even when the server does not answer', () => {
    expect(signedIn()).toContain('Se déconnecter')
  })
  it('offers the light theme, the dark one being the default', () => {
    expect(signedIn()).toContain('aria-label="Passer au thème clair"')
  })
  it('forgets the session of this browser', () => {
    pb.authStore.save('token', null)
    signOut()
    expect(pb.authStore.token).toBe('')
  })
})

describe('signed out', () => {
  const header = (html: string) => /<header.*<\/header>/.exec(html)?.[0] ?? ''

  it('offers to sign in, without menu nor profile', () => {
    const html = render(<SignIn />, '/', { methods: { sso: { name: 'sso' }, password: false } })
    expect(header(html)).toMatch(/icon\.svg.*Pantry Radar.*Passer au thème clair.*Se connecter/)
    expect(header(html)).not.toMatch(/<nav|Se déconnecter/)
    // The button of the page stays.
    expect(html.split('>Se connecter<')).toHaveLength(3)
  })
  it('has no button for the demo, which asks for a password', () => {
    const html = render(<SignIn />, '/', { methods: { sso: undefined, password: true } })
    expect(header(html)).toContain('Pantry Radar')
    expect(html).not.toContain('Se connecter')
  })
  it('keeps the bar while the sign-in ends', () => {
    expect(header(render(<Callback />, '/auth/callback', {}))).toContain('Pantry Radar')
  })
})
