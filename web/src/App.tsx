import { useSyncExternalStore } from 'react'
import { NavLink, Navigate, Outlet, Route, Routes } from 'react-router'
import { pb } from './api/client'
import { useRefreshAfterScans } from './api/scans'
import { t } from './i18n'
import { Administration, ScanPage } from './screens/Administration'
import { Habits } from './screens/Habits'
import { ItemPage } from './screens/ItemPage'
import { List } from './screens/List'
import { Pantry } from './screens/Pantry'
import { ReceiptPage, Receipts } from './screens/Receipts'
import { Review } from './screens/Review'
import { Callback, SignIn } from './screens/SignIn'
import { StorePlan } from './screens/StorePlan'
import { SortLabels } from './screens/SortLabels'
import { AccountHeader } from './ui/Account'
import { Icon } from './ui/kit'

const useSignedIn = () => useSyncExternalStore((changed) => pb.authStore.onChange(changed), () => pb.authStore.isValid)

export function App() {
  const signedIn = useSignedIn()
  return (
    <Routes>
      <Route path="/auth/callback" element={<Callback />} />
      {signedIn ? (
        <Route element={<Tabs />}>
          <Route index element={<Pantry />} />
          <Route path="revue" element={<Review />} />
          <Route path="ranger" element={<SortLabels />} />
          <Route path="liste" element={<List />} />
          <Route path="habitudes" element={<Habits />} />
          <Route path="habitudes/:id" element={<ItemPage />} />
          <Route path="plan" element={<StorePlan />} />
          <Route path="administration" element={<Administration />} />
          <Route path="administration/collectes/:id" element={<ScanPage />} />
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

const tabs = [
  { to: '/', icon: 'pantry', label: t.tabs.pantry },
  { to: '/liste', icon: 'list', label: t.tabs.list },
  { to: '/habitudes', icon: 'habits', label: t.tabs.habits },
  { to: '/plan', icon: 'plan', label: t.tabs.plan },
  { to: '/administration', icon: 'admin', label: t.tabs.admin },
] as const

/** What surrounds every screen of someone signed in. */
export function Tabs() {
  useRefreshAfterScans()
  return (
    // Clipped: a card being swiped must not widen the page.
    <div className="flex min-h-dvh flex-col overflow-x-clip">
      <AccountHeader />
      <Outlet />
      <nav className="fixed inset-x-0 bottom-0 border-t border-border bg-surface pb-[env(safe-area-inset-bottom)]">
        {/* As wide as their names: five equal columns are too narrow for "Administration" on a phone. */}
        <ul className="mx-auto flex max-w-lg">
          {tabs.map((tab) => (
            <li key={tab.to} className="flex-auto">
              <NavLink to={tab.to} end={tab.to === '/'} className={({ isActive }) => `flex min-h-16 flex-col items-center justify-center text-xs font-semibold ${isActive ? 'bg-muted text-primary' : 'text-text-muted'}`}>
                <Icon name={tab.icon} />
                {tab.label}
              </NavLink>
            </li>
          ))}
        </ul>
      </nav>
    </div>
  )
}
