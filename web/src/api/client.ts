import PocketBase, { ClientResponseError } from 'pocketbase'

export const pb = new PocketBase('/')
// Screens share queries through react-query: PocketBase must not cancel them.
pb.autoCancellation(false)

export type Kind = 'cyclic' | 'always' | 'occasional'
export type Status = 'low' | 'ok' | 'unknown' | 'forgotten'
export type Signal = 'still_have' | 'ran_out' | 'bought_elsewhere'

export interface Item {
  id: string
  name: string
  kind: Kind
  manualDays: number
}

export interface Shelf {
  item: Item
  status: Status
  unitDays: number
  daysLeft: number
  level: number
  lastPurchase: string
  purchases: number
  onList: boolean
  review: boolean
}

export interface ListEntry {
  item: Item
  done: boolean
}

export interface LabelUse {
  label: string
  department: string
  count: number
  last: string
}

export interface Insight {
  shelf: Shelf
  trend: '' | 'faster' | 'slower'
  bought: { on: string; quantity: number }[]
  priceLabel: string
  perKilo: boolean
  prices: { on: string; cents: number }[]
  labels: string[]
}

export interface Amount {
  name: string
  cents: number
}

export interface Overview {
  receipts: number
  since: string
  averageBasketCents: number
  tripsPerMonth: number
  months: Amount[]
  departments: Amount[]
}

export interface Me {
  email: string
  name: string
  canScan: boolean
  /** 0 when the age of the mails is not limited. */
  scanMaxDays: number
}

export interface ScanStep {
  name: 'open' | 'search' | 'read' | 'save' | 'settle'
  state: 'waiting' | 'running' | 'done' | 'failed' | 'skipped'
  ms: number
}

export interface Scan {
  id: string
  origin: 'app' | 'schedule'
  status: 'running' | 'done' | 'incomplete' | 'failed'
  startedAt: string
  ms: number
  error: string
  steps: ScanStep[]
  found: number
  new: number
  read: number
  unreadable: number
  imported: number
  known: number
  removed: number
}

async function send<T>(method: string, path: string, body?: unknown): Promise<T> {
  try {
    return await pb.send<T>(`/api/placard/${path}`, { method, body: body as Record<string, unknown> })
  } catch (error) {
    // The session ended, or the account left ALLOWED_EMAILS: back to the sign-in screen.
    if (error instanceof ClientResponseError && (error.status === 401 || error.status === 403)) pb.authStore.clear()
    throw error
  }
}

const id = encodeURIComponent

export const api = {
  me: () => send<Me>('GET', 'me'),
  pantry: () => send<Shelf[]>('GET', 'pantry'),
  items: () => send<Item[]>('GET', 'items'),
  updateItem: (item: Item) => send<Item>('PATCH', `items/${id(item.id)}`, item),
  insight: (itemId: string) => send<Insight>('GET', `items/${id(itemId)}/insight`),
  signal: (itemId: string, kind: Signal) => send<void>('POST', `items/${id(itemId)}/signals`, { kind }),
  list: () => send<ListEntry[]>('GET', 'list'),
  add: (itemId: string) => send<void>('POST', 'list', { itemId }),
  addByName: (name: string) => send<void>('POST', 'list', { name }),
  check: (itemId: string, done: boolean) => send<void>('PATCH', `list/${id(itemId)}`, { done }),
  remove: (itemId: string) => send<void>('DELETE', `list/${id(itemId)}`),
  labels: () => send<LabelUse[]>('GET', 'labels'),
  assign: (label: string, name: string) => send<Item>('POST', 'labels', { label, name }),
  ignore: (label: string) => send<void>('POST', 'labels', { label, ignore: true }),
  overview: () => send<Overview>('GET', 'overview'),
  imports: () => send<{ last: string; failed: { messageId: string; error: string; at: string }[] }>('GET', 'imports'),
  scan: () => send<{ id: string }>('POST', 'scan'),
  scans: () => send<Scan[]>('GET', 'scans'),
  scanRun: (scanId: string) => send<Scan>('GET', `scans/${id(scanId)}`),
}
