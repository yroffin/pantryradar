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

/** A shelf of the pantry, with the products bought, the usual one first. */
export interface PantryShelf extends Shelf {
  products: { id: string; name: string; /** The name suggested for a family of its own. */ family: string }[]
  /** Where it is usually bought, as printed. Empty when not known. */
  department: string
  /** Where it stands on the map, empty in the reserve. */
  aisleId: string
  aisle: string
  /** Someone put it there. Otherwise, its department has the name of the aisle. */
  placed: boolean
}

/** An aisle of the map. The ranks of a column go 0, 1, 2... */
export interface Aisle {
  id: string
  name: string
  column: number
  rank: number
}

export interface ListEntry {
  item: Item
  /** The product asked for, else the usual one. It may be empty. */
  product: string
  done: boolean
}

/** The shop of a receipt. Empty when it is not known. */
export type Retailer = '' | 'u' | 'carrefour' | 'fourgon'

/** The kind of shop of a retailer. Empty when there is none. */
export type Banner = '' | 'contact' | 'market' | 'express'

/** How a receipt came: a mail of the shop, a mail of the household, or a file given in the app. */
export type Channel = '' | 'shop_mail' | 'forwarded' | 'upload'

export interface LabelUse {
  label: string
  department: string
  count: number
  last: string
  /** The names suggested; empty when the label holds no word. */
  product: string
  family: string
  /** Words of the product that may be cut short. */
  toCheck: string[]
  /** No need was recognised: the family is only the name of the product. */
  familyToCheck: boolean
  similar: Followed[]
  /** The shops that printed it. */
  retailers: Retailer[]
}

/** The names chosen for a label. */
export interface LabelNames {
  label: string
  product: string
  family: string
}

export type Refusal = 'unknown' | 'sorted' | 'name' | 'family'

/** The label that made a batch refused, when the server names one. */
export function refusalOf(error: unknown): { label: string; reason: Refusal } | null {
  if (!(error instanceof ClientResponseError)) return null
  const { label, reason } = error.response as { label?: string; reason?: Refusal }
  return label && reason ? { label, reason } : null
}

/** The name already given to another aisle, family or product, when it is why the server refused. */
export function takenName(error: unknown): string | null {
  if (!(error instanceof ClientResponseError)) return null
  return (error.response as { taken?: string }).taken ?? null
}

/** The family that left the reserve since it was proposed, when it is why the server refused. */
export function movedName(error: unknown): string | null {
  if (!(error instanceof ClientResponseError)) return null
  return (error.response as { moved?: string }).moved ?? null
}

/** A family of the reserve. */
export interface WaitingFamily {
  itemId: string
  name: string
  /** The aisle that the receipts tell, when it is not the one proposed. */
  otherAisle: string
}

/** Where the families of the reserve could stand. An aisle without ID would be created. */
export interface StockProposal {
  aisles: (Aisle & { families: WaitingFamily[] })[]
  /** Those that nothing places. */
  unknown: WaitingFamily[]
}

/** An aisle, created when it has no ID, with the families to place in it. */
export type ChosenAisle = Aisle & { itemIds: string[] }

/** A product already followed, with the name of its family. */
export interface Followed {
  product: string
  family: string
}

/** What the receipts of a shop hold of a label. */
export interface LabelSource {
  label: string
  retailer: Retailer
  count: number
  /** The latest receipt. */
  number: string
  at: string
}

export interface ProductInsight {
  id: string
  name: string
  labels: string[]
  /** By label, then by shop. */
  sources: LabelSource[]
  /** One entry per day, in packs of this product. */
  bought: { on: string; quantity: number }[]
  perKilo: boolean
  prices: { on: string; cents: number }[]
}

export interface Insight {
  shelf: Shelf
  trend: '' | 'faster' | 'slower'
  /** The usual one first. */
  products: ProductInsight[]
  /** The product the list asks for, by its ID. Empty when there is none. */
  listed: string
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
  /** Over 90 days, the largest place first. */
  spending: { cents: number; places: PlaceSpend[] }
}

/** What was spent in an aisle of the map, else in a department; without either, its name is empty. */
export interface PlaceSpend {
  name: string
  cents: number
  families: { itemId: string; name: string; cents: number }[]
  unsortedCents: number
  ignoredCents: number
}

export interface Me {
  email: string
  name: string
  canScan: boolean
  /** 0 when the age of the mails is not limited. */
  scanMaxDays: number
  /** The server accepts them at each collection: nothing to choose. */
  acceptWithoutDmarc: boolean
  /** Where to send the receipts of the shops that send no mail. Empty without mailbox. */
  forwardTo: string
}

export interface ScanStep {
  name: 'open' | 'search' | 'read' | 'save' | 'settle'
  state: 'waiting' | 'running' | 'done' | 'failed' | 'skipped'
  ms: number
}

export interface Scan {
  id: string
  /** An upload is not a collection of mails: files were loaded. */
  origin: 'app' | 'schedule' | 'upload'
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
  reread: number
  stillInvalid: number
  /** Those of what was imported, or could not be read. */
  shops: { retailer: Retailer; banner: Banner }[]
}

export type SourceKind = 'pdf' | 'text' | 'mail'

export interface MailTrace {
  id: string
  messageId: string
  /** '' when the mail gives none, or was read before they were kept. */
  subject: string
  sentAt: string
  error: string
  at: string
  readerVersion: number
  retailer: Retailer
  banner: Banner
  channel: Channel
  kept: SourceKind[]
}

export interface Receipt {
  number: string
  purchasedAt: string
  store: string
  retailer: Retailer
  banner: Banner
  channel: Channel
  totalCents: number
  lineCount: number
  pieces: number
  invalidated: boolean
  /** Why the last new reading failed. The receipt is as it was before. */
  problem: string
}

/** A receipt with what it spent in each aisle of the map, else in the department where it is usual to buy it.
 *  The name is empty for what has neither. */
export interface PlacedReceipt extends Receipt {
  places: Amount[]
}

export interface ReceiptLine {
  department: string
  label: string
  cents: number
  quantity: number
  weightGrams: number
  /** For one piece, or one kilogram when there is a weight. */
  unitPriceCents: number
}

export interface ReceiptDetail extends Receipt {
  lines: ReceiptLine[]
  text: string
  hasPdf: boolean
  /** 0 and '' when the reading is not known. */
  readerVersion: number
  readAt: string
  mails: MailTrace[]
}

/** What was read in a file. The receipt of a refused file only tells its shop. */
export interface Uploaded {
  state: 'ready' | 'loaded' | 'known' | 'refused' | 'unknown'
  reason: string
  receipt: Receipt
  lines: ReceiptLine[]
  /** It takes the place of an invalidated receipt. */
  replaces: boolean
  newLabels: string[]
}

/** A line of a receipt found by a search. */
export interface FoundPurchase extends ReceiptLine {
  number: string
  retailer: Retailer
  banner: Banner
  purchasedAt: string
  /** Shown, but in no count nor total. */
  invalidated: boolean
}

export interface FoundLabel {
  label: string
  /** Empty when the label is not sorted. */
  product: string
  count: number
  cents: number
  purchases: FoundPurchase[]
}

/** A jar, the labels to sort or the ignored ones, with what a search found there. */
export interface FoundPlace {
  place: 'jar' | 'unsorted' | 'ignored'
  /** The family of the jar, empty for the other places. */
  itemId: string
  item: string
  count: number
  cents: number
  labels: FoundLabel[]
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

/** In order, without their names: the server has no use for them. */
function sendFiles(path: string, files: File[]): Promise<Uploaded[]> {
  const body = new FormData()
  files.forEach((content, i) => body.append('files', content, `${i + 1}.pdf`))
  return send<Uploaded[]>('POST', path, body)
}

const tooBig = (): Uploaded => ({
  state: 'refused', reason: 'the file is too big', lines: [], replaces: false, newLabels: [],
  receipt: {
    number: '', purchasedAt: '', store: '', retailer: '', banner: '', channel: '', totalCents: 0, lineCount: 0, pieces: 0,
    invalidated: false, problem: '',
  },
})

/** The limits of the server, told before sending. */
export const maxFiles = 20
const maxSize = 5 * 1024 * 1024

/** What is too big for the server is refused here, without being sent. */
async function analyse(files: File[]): Promise<Uploaded[]> {
  const small = files.filter((f) => f.size <= maxSize)
  const read = small.length > 0 ? await sendFiles('uploads/analyse', small) : []
  return files.map((f) => read[small.indexOf(f)] ?? tooBig())
}

/** The routes want the session in a header, which a plain link cannot send. */
async function file(path: string): Promise<Blob> {
  const answer = await fetch(`/api/placard/${path}`, { headers: { Authorization: pb.authStore.token } })
  if (answer.status === 401 || answer.status === 403) pb.authStore.clear()
  if (!answer.ok) throw new Error(`${path}: ${answer.status}`)
  return answer.blob()
}

const id = encodeURIComponent

export const api = {
  me: () => send<Me>('GET', 'me'),
  pantry: () => send<PantryShelf[]>('GET', 'pantry'),
  items: () => send<Item[]>('GET', 'items'),
  updateItem: (item: Item) => send<Item>('PATCH', `items/${id(item.id)}`, item),
  aisles: () => send<Aisle[]>('GET', 'aisles'),
  createAisle: (aisle: Omit<Aisle, 'id'>) => send<Aisle>('POST', 'aisles', aisle),
  updateAisle: ({ id: aisleId, ...aisle }: Aisle) => send<void>('PATCH', `aisles/${id(aisleId)}`, aisle),
  deleteAisle: (aisleId: string) => send<void>('DELETE', `aisles/${id(aisleId)}`),
  /** In an aisle, in a new one, or in the reserve with an empty ID. */
  place: (itemIds: string[], to: { aisleId: string } | { aisle: Omit<Aisle, 'id'> }) => send<{ aisleId: string }>('POST', 'items/place', { itemIds, ...to }),
  stockProposal: () => send<StockProposal>('GET', 'aisles/proposal'),
  /** All or nothing. It gives the IDs of the aisles created. */
  stock: (aisles: ChosenAisle[]) => send<{ created: string[] }>('POST', 'aisles/stock', { aisles }),
  /** Forgets all that was sorted and arranged. The receipts stay. */
  reset: () => send<void>('POST', 'reset'),
  renameProduct: (productId: string, name: string) => send<void>('PATCH', `products/${id(productId)}`, { name }),
  /** To a family, or to a new one in an aisle, or in the reserve with an empty ID. */
  moveProduct: (productId: string, to: { itemId: string } | { family: string; aisleId: string }) => send<{ itemId: string }>('POST', `products/${id(productId)}/move`, to),
  insight: (itemId: string) => send<Insight>('GET', `items/${id(itemId)}/insight`),
  signal: (itemId: string, kind: Signal) => send<void>('POST', `items/${id(itemId)}/signals`, { kind }),
  list: () => send<ListEntry[]>('GET', 'list'),
  add: (itemId: string, productId?: string) => send<void>('POST', 'list', { itemId, productId }),
  addByName: (name: string) => send<void>('POST', 'list', { name }),
  check: (itemId: string, done: boolean) => send<void>('PATCH', `list/${id(itemId)}`, { done }),
  remove: (itemId: string) => send<void>('DELETE', `list/${id(itemId)}`),
  labels: () => send<LabelUse[]>('GET', 'labels'),
  products: () => send<Followed[]>('GET', 'products'),
  assign: (label: string, product: string, family: string) => send<void>('POST', 'labels', { label, product, family }),
  assignAll: (labels: LabelNames[]) => send<void>('POST', 'labels/batch', { labels }),
  ignore: (label: string) => send<void>('POST', 'labels', { label, ignore: true }),
  ignoredLabels: () => send<string[]>('GET', 'labels/ignored'),
  forget: (labels: string[]) => send<void>('POST', 'labels/forget', { labels }),
  overview: () => send<Overview>('GET', 'overview'),
  imports: () => send<{ last: string; failed: MailTrace[] }>('GET', 'imports'),
  receipts: () => send<PlacedReceipt[]>('GET', 'receipts'),
  searchReceipts: (words: string) => send<FoundPlace[]>('GET', `receipts/search?q=${encodeURIComponent(words)}`),
  receipt: (number: string) => send<ReceiptDetail>('GET', `receipts/${id(number)}`),
  invalidate: (number: string) => send<void>('POST', `receipts/${id(number)}/invalidate`),
  rereadAll: () => send<{ id: string }>('POST', 'receipts/reread'),
  file,
  analyse,
  load: (files: File[]) => sendFiles('uploads', files),
  scan: (withoutDmarc: boolean) => send<{ id: string }>('POST', 'scan', { withoutDmarc }),
  scans: () => send<Scan[]>('GET', 'scans'),
  scanRun: (scanId: string) => send<Scan>('GET', `scans/${id(scanId)}`),
}
