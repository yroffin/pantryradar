import { useEffect, useState } from 'react'
import { pb } from '../api/client'
import picture from '../assets/splash.webp'
import { t } from '../i18n'
import { firstPhase, loaded, onReplay, skipped, steps } from './opening'

// Kept by the browser until the tab or the installed app is closed.
const seenKey = 'placard.splash'

/** The opening screen, above the app, which starts loading its data behind it (ADR 0019). */
export function Splash() {
  const [phase, setPhase] = useState(() => firstPhase(location.pathname, sessionStorage.getItem(seenKey) !== null, pb.authStore.isValid))
  useEffect(() => onReplay(() => setPhase('waiting')), [])
  useEffect(() => {
    if (phase === 'gone') return
    sessionStorage.setItem(seenKey, '1')
    const skip = () => setPhase(skipped)
    const timer = setTimeout(() => setPhase(steps[phase].to), steps[phase].ms)
    addEventListener('keydown', skip)
    return () => {
      clearTimeout(timer)
      removeEventListener('keydown', skip)
    }
  }, [phase])
  if (phase === 'gone') return null
  return (
    <button type="button" className="splash" data-phase={phase} aria-label={t.splash.skip} onClick={() => setPhase(skipped)}>
      <span className="splash-frame">
        <img className="splash-picture" src={picture} alt="" onLoad={() => setPhase(loaded)} onError={() => setPhase(skipped)} />
        <span className="splash-sweep" />
        <span className="splash-track"><span className="splash-bar" /></span>
      </span>
    </button>
  )
}
