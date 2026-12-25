import { MutationCache, QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MotionConfig } from 'motion/react'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { refreshSession } from './api/auth'
import { pb } from './api/client'
import { App } from './App'
import { Splash } from './ui/Splash'
import { paintBrowserBar } from './ui/theme'
import './index.css'

const client: QueryClient = new QueryClient({
  defaultOptions: { queries: { retry: 1, staleTime: 30_000 } },
  // Everything is computed from the same facts: any write refreshes every screen.
  mutationCache: new MutationCache({ onSuccess: () => client.invalidateQueries() }),
})
// Nothing of a household must stay in memory for the next account.
pb.authStore.onChange((token) => {
  if (!token) client.clear()
})
void refreshSession()
paintBrowserBar()

const root = document.getElementById('root')
if (!root) throw new Error('#root is missing')
createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <MotionConfig reducedMotion="user">
        <Splash />
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </MotionConfig>
    </QueryClientProvider>
  </StrictMode>,
)
