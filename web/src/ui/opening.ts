export type Phase = 'waiting' | 'playing' | 'leaving' | 'gone'

/** Where each phase goes by itself, and after how long. A picture that is late is given up. */
export const steps: Record<Exclude<Phase, 'gone'>, { to: Phase; ms: number }> = {
  waiting: { to: 'leaving', ms: 1000 },
  playing: { to: 'leaving', ms: 2300 },
  leaving: { to: 'gone', ms: 450 },
}

/** Once per opening of the app, for someone signed in. The others see it when they sign in. */
export const firstPhase = (path: string, seen: boolean, signedIn: boolean): Phase =>
  seen || !signedIn || path.startsWith('/auth/') ? 'gone' : 'waiting'

export const loaded = (phase: Phase): Phase => (phase === 'waiting' ? 'playing' : phase)
export const skipped = (phase: Phase): Phase => (phase === 'gone' ? 'gone' : 'leaving')

const replayed = new EventTarget()
/** Plays the opening screen above the app, after a sign-in. */
export const replay = () => void replayed.dispatchEvent(new Event('replay'))
export function onReplay(play: () => void) {
  replayed.addEventListener('replay', play)
  return () => replayed.removeEventListener('replay', play)
}
