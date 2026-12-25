import type { Banner, Channel, MailTrace, Receipt, Retailer } from '../api/client'
import { t } from '../i18n'
import { Icon } from './kit'

type Way = Exclude<Channel, ''>

/** A shop whose receipts the app reads, with the usual way they come. */
export interface Shop {
  retailer: Exclude<Retailer, ''>
  banner: Banner
  way: Way
  mark: string
  colour: string
}

export const shops: Shop[] = [
  { retailer: 'u', banner: '', way: 'shop_mail', mark: 'U', colour: 'bg-jar-2' },
  { retailer: 'carrefour', banner: 'market', way: 'forwarded', mark: 'CM', colour: 'bg-jar-4' },
  { retailer: 'carrefour', banner: 'express', way: 'forwarded', mark: 'CE', colour: 'bg-jar-4' },
  { retailer: 'carrefour', banner: 'contact', way: 'forwarded', mark: 'CC', colour: 'bg-jar-4' },
  { retailer: 'fourgon', banner: '', way: 'upload', mark: 'F', colour: 'bg-jar-5' },
]

type From = { retailer: Retailer; banner: Banner }
/** Its name in an address. */
export const shopKey = ({ retailer, banner }: From) => (banner ? `${retailer}-${banner}` : retailer)
export const shopOf = (from: From) => shops.find((s) => shopKey(s) === shopKey(from))

/** What came from each shop. One without receipt has its usual way. */
export function byShop(receipts: Receipt[], failed: MailTrace[]) {
  const order: Way[] = ['shop_mail', 'forwarded', 'upload']
  return shops.map((shop) => {
    const theirs = receipts.filter((r) => shopKey(r) === shopKey(shop))
    const ways = order.filter((way) => theirs.some((r) => r.channel === way))
    const last = theirs.reduce((latest, r) => (r.purchasedAt > latest ? r.purchasedAt : latest), '')
    return { shop, count: theirs.length, last, ways: ways.length > 0 ? ways : [shop.way], unreadable: failed.filter((m) => shopKey(m) === shopKey(shop)).length }
  })
}

/** Its letters and its colour. The name is always written or said beside them. */
function signOf(from: From) {
  const shop = shopOf(from)
  return shop ? { mark: shop.mark, tone: `text-on-highlight ${shop.colour}` } : { mark: '?', tone: 'bg-muted text-text' }
}

export function ShopMark({ from }: { from: From }) {
  const { mark, tone } = signOf(from)
  return <span aria-hidden="true" className={`grid size-11 shrink-0 place-items-center rounded-card font-extrabold ${tone}`}>{mark}</span>
}

/** What holds a receipt on the rail. */
export function ShopClip({ from }: { from: From }) {
  const { mark, tone } = signOf(from)
  return <span aria-hidden="true" className={`grid h-5 w-6.5 shrink-0 place-items-center rounded-b-md text-xs leading-none font-extrabold ${tone}`}>{mark}</span>
}

/** The ground of what comes from a shop. */
export const shopColour = (from: From) => shopOf(from)?.colour ?? 'bg-muted'

export const wayIcons = { shop_mail: 'mail', forwarded: 'forward', upload: 'upload' } as const

/** The way a receipt came, in words beside its icon, or for a screen reader only. */
export function WayOf({ channel, unseen = false }: { channel: Channel; unseen?: boolean }) {
  return (
    <>
      {channel && <span className="flex h-5 shrink-0 items-center"><Icon name={wayIcons[channel]} size={16} /></span>}
      <span className={unseen ? 'sr-only' : ''}>{t.receipts.way(channel)}</span>
    </>
  )
}

/** What the signs mean, for those that these receipts have. */
export function OriginKey({ receipts }: { receipts: (From & { channel: Channel })[] }) {
  const met: From[] = shops.filter((s) => receipts.some((r) => shopKey(r) === shopKey(s)))
  const unknown = receipts.find((r) => !shopOf(r))
  const ways = (Object.keys(wayIcons) as Way[]).filter((way) => receipts.some((r) => r.channel === way))
  return (
    <ul aria-label={t.receipts.key} className="flex flex-wrap gap-x-5 gap-y-2 text-sm">
      {[...met, ...(unknown ? [unknown] : [])].map((from) => (
        <li key={shopKey(from)} className="flex items-center gap-2"><ShopClip from={from} />{t.receipts.shop(from)}</li>
      ))}
      {ways.map((way) => <li key={way} className="flex items-center gap-1.5 text-text-muted"><WayOf channel={way} /></li>)}
    </ul>
  )
}

export function WayIn({ way }: { way: Way }) {
  return (
    <span className={`inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-sm font-semibold ${way === 'upload' ? 'bg-highlight text-on-highlight' : 'bg-muted text-text'}`}>
      <Icon name={wayIcons[way]} size={16} />
      {t.uploads.ways[way]}
    </span>
  )
}
