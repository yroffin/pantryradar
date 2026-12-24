import { ClientResponseError } from 'pocketbase'
import { pb } from './client'

// The OpenID provider (Cloudflare Access) sends people back to our own page, with a code
// only this browser can use. We do not use PocketBase's popup flow (/api/oauth2-redirect):
// see ADR 0005 and ADR 0008.
const pendingKey = 'placard.signin'
/** The name the server gives our OpenID provider (ProviderName in Go). */
const provider = 'sso'
const redirectURL = () => `${location.origin}/auth/callback`

interface Pending {
  state: string
  codeVerifier: string
}

export async function signInMethods() {
  const methods = await pb.collection('users').listAuthMethods()
  return {
    sso: methods.oauth2.providers.find((p) => p.name === provider),
    password: methods.password.enabled,
  }
}

export async function signInWithProvider() {
  const { sso } = await signInMethods()
  if (!sso) throw new Error('OpenID sign-in is not configured')
  const pending: Pending = { state: sso.state, codeVerifier: sso.codeVerifier }
  localStorage.setItem(pendingKey, JSON.stringify(pending))
  location.assign(sso.authURL + encodeURIComponent(redirectURL()))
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
    await pb.collection('users').authWithOAuth2Code(provider, code, pending.codeVerifier, redirectURL())
    return 'ok'
  } catch (error) {
    return error instanceof ClientResponseError && error.status === 403 ? 'refused' : 'failed'
  }
}

export const signInDemo = (password: string) =>
  pb.collection('users').authWithPassword('demo@example.com', password)

/** Ends the session of this browser. The provider keeps its own (ADR 0020). */
export const signOut = () => pb.authStore.clear()

/** Extends the session at startup. Being offline is not a reason to sign out. */
export async function refreshSession() {
  if (!pb.authStore.isValid) return
  try {
    await pb.collection('users').authRefresh()
  } catch (error) {
    if (error instanceof ClientResponseError && (error.status === 401 || error.status === 403)) pb.authStore.clear()
  }
}
