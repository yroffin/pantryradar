import { useSyncExternalStore } from 'react'
import { Navigate, Outlet, Route, Routes } from 'react-router'
import { pb } from './api/client'
import { useRefreshAfterScans } from './api/scans'
import { Administration, ScanPage } from './screens/Administration'
import { Guide } from './screens/Guide'
import { Habits } from './screens/Habits'
import { ItemPage } from './screens/ItemPage'
import { List } from './screens/List'
import { Pantry } from './screens/Pantry'
import { ReceiptPage, Receipts } from './screens/Receipts'
import { Review } from './screens/Review'
import { Callback, SignIn } from './screens/SignIn'
import { StorePlan } from './screens/StorePlan'
import { SortLabels } from './screens/SortLabels'
import { Upload } from './screens/Upload'
import { Page } from './ui/kit'
import { SignedInBar } from './ui/TopBar'

const useSignedIn = () => useSyncExternalStore((changed) => pb.authStore.onChange(changed), () => pb.authStore.isValid)

export function App() {
  const signedIn = useSignedIn()
  return (
    <Routes>
      <Route path="/auth/callback" element={<Callback />} />
      {signedIn ? (
        <Route element={<Frame />}>
          <Route index element={<Pantry />} />
          <Route path="revue" element={<Review />} />
          <Route path="ranger" element={<SortLabels />} />
          <Route path="liste" element={<List />} />
          <Route path="habitudes" element={<Habits />} />
          <Route path="habitudes/:id" element={<ItemPage />} />
          <Route path="plan" element={<StorePlan />} />
          <Route path="guide" element={<Guide />} />
          <Route path="administration" element={<Administration />} />
          <Route path="administration/collectes/:id" element={<ScanPage />} />
          <Route path="administration/fichiers" element={<Upload />} />
          <Route path="administration/tickets" element={<Receipts />} />
          <Route path="administration/tickets/:number" element={<ReceiptPage />} />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Route>
      ) : (
        <Route path="*" element={<SignIn />} />
      )}
    </Routes>
  )
}

/** What surrounds every screen of someone signed in. */
export function Frame() {
  useRefreshAfterScans()
  return (
    <Page>
      <SignedInBar />
      <Outlet />
    </Page>
  )
}
