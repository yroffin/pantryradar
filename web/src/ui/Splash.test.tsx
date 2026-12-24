import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, describe, expect, it, vi } from 'vitest'
import styles from '../index.css?raw'
import { pb } from '../api/client'
import { firstPhase, loaded, onReplay, replay, skipped, steps, type Phase } from './opening'
import { Splash } from './Splash'

function shown(pathname: string, seen: boolean, signedIn = true) {
  vi.spyOn(pb.authStore, 'isValid', 'get').mockReturnValue(signedIn)
  vi.stubGlobal('location', { pathname })
  vi.stubGlobal('sessionStorage', { getItem: () => (seen ? '1' : null) })
  return renderToStaticMarkup(<Splash />)
}
/** How long the screen stays when nobody touches it. */
function lasts(phase: Phase): number {
  return phase === 'gone' ? 0 : steps[phase].ms + lasts(steps[phase].to)
}

describe('opening screen', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
  })

  it('shows the picture when the app opens, with a named button to skip it', () => {
    const html = shown('/', false)
    expect(html).toContain('splash.webp')
    expect(html).toContain('aria-label="Passer l’écran d’ouverture"')
  })
  it('shows once per opening', () => {
    expect(shown('/', true)).toBe('')
  })
  it('waits for the sign-in when nobody is signed in', () => {
    expect(shown('/', false, false)).toBe('')
    expect(firstPhase('/auth/callback', false, true)).toBe('gone')
  })
  it('leaves by itself within 3 seconds', () => {
    expect(loaded('waiting')).toBe('playing')
    expect(lasts('playing')).toBeLessThanOrEqual(3000)
  })
  it('does not wait for a late picture', () => {
    expect(steps.waiting).toEqual({ to: 'leaving', ms: 1000 })
    expect(loaded('leaving')).toBe('leaving')
  })
  it('is skipped at any time, and never comes back', () => {
    expect(skipped('waiting')).toBe('leaving')
    expect(skipped('playing')).toBe('leaving')
    expect(skipped('gone')).toBe('gone')
  })
  it('plays again when asked, until nobody listens', () => {
    const play = vi.fn()
    const stop = onReplay(play)
    replay()
    stop()
    replay()
    expect(play).toHaveBeenCalledTimes(1)
  })
  it('moves only when the system allows it', () => {
    const splash = styles.slice(styles.indexOf('.splash {'), styles.indexOf('@keyframes'))
    const [still] = splash.split('@media (prefers-reduced-motion: no-preference)')
    expect(splash).toContain('animation:')
    expect(still).not.toMatch(/animation:|transition:/)
  })
})
