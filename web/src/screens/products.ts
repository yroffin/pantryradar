import { api, type PantryShelf, type ProductInsight } from '../api/client'
import { t } from '../i18n'

/** The product to order: the one chosen, else the one the list asks for, else the usual one.
 *  Nothing to choose under two products. */
export function productToOrder(products: { id: string }[], listed: string, chosen: string): string | undefined {
  if (products.length < 2) return undefined
  return [chosen, listed].find((id) => products.some((p) => p.id === id)) ?? products[0]?.id
}

export type Answer = 'take' | 'keep'

/** Saves the answer to a card of the review. Only what is taken has a product. */
export function saveAnswer({ item, products }: PantryShelf, how: Answer, chosen: string): Promise<void> {
  return how === 'take' ? api.add(item.id, productToOrder(products, '', chosen)) : api.signal(item.id, 'still_have')
}

/** The product whose purchases and price are shown: the one chosen, else the usual one. */
export function productShown(products: ProductInsight[], chosen: string): ProductInsight | undefined {
  return products.find((p) => p.id === chosen) ?? products[0]
}

/** What to say of the price of a product. "" when it was never bought. */
export function priceText({ prices }: ProductInsight): string {
  const [first, last] = [prices[0], prices.at(-1)]
  if (!first || !last) return ''
  return prices.length === 1 ? t.item.boughtOnce(last.cents, last.on) : t.item.priceChange(first.cents, last.cents, first.on)
}
