import { ClientResponseError } from 'pocketbase'
import { pb } from './client'

// Google sends people back to our own page, with a code only this browser can use. We do
// not use PocketBase's popup flow (/api/oauth2-redirect): see ADR 0005.
const pendingKey = 'placard.signin'
const redirectURL = () => `${location.origin}/auth/callback`

interface Pending {
  state: string
  codeVerifier: string
}

export async function signInMethods() {
  const methods = await pb.collection('users').listAuthMethods()
  return {
    google: methods.oauth2.providers.find((p) => p.name === 'google'),
    password: methods.password.enabled,
  }
}

export async function signInWithGoogle() {
  const { google } = await signInMethods()
  if (!google) throw new Error('Google sign-in is not configured')
  const pending: Pending = { state: google.state, codeVerifier: google.codeVerifier }
  localStorage.setItem(pendingKey, JSON.stringify(pending))
  location.assign(google.authURL + encodeURIComponent(redirectURL()))
}

/** Ends the sign-in. Returns 'refused' when the account is not in the household. */
export async function finishSignIn(query: URLSearchParams): Promise<'ok' | 'failed' | 'refused'> {
  const saved = localStorage.getItem(pendingKey)
  localStorage.removeItem(pendingKey)
  const code = query.get('code')
  if (!saved || !code) return 'failed'
  const pending = JSON.parse(saved) as Pending
  if (query.get('state') !== pending.state) return 'failed'
  try {
    await pb.collection('users').authWithOAuth2Code('google', code, pending.codeVerifier, redirectURL())
    return 'ok'
  } catch (error) {
    return error instanceof ClientResponseError && error.status === 403 ? 'refused' : 'failed'
  }
}

export const signInDemo = (password: string) =>
  pb.collection('users').authWithPassword('demo@example.com', password)

/** Extends the session at startup. Being offline is not a reason to sign out. */
export async function refreshSession() {
  if (!pb.authStore.isValid) return
  try {
    await pb.collection('users').authRefresh()
  } catch (error) {
    if (error instanceof ClientResponseError && (error.status === 401 || error.status === 403)) pb.authStore.clear()
  }
}
