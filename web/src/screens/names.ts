import type { Followed, LabelUse } from '../api/client'

/** The form used to compare names: lower case, without accents. Same rule as the server. */
export const fold = (name: string) =>
  name.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replaceAll('œ', 'oe').replaceAll('æ', 'ae').replaceAll('’', '\'').trim().replace(/\s+/g, ' ')

/** The first word, in the singular. */
const firstWord = (name: string) => {
  const word = fold(name).split(' ')[0] ?? ''
  return word.length > 3 ? word.replace(/[sx]$/, '') : word
}

/** What a person changed for one label. Nothing yet: the suggestions show. */
export interface Draft {
  label: string
  product?: string
  family?: string
}

export interface Names {
  product: string
  family: string
  /** The product exists: its family is not chosen here. */
  known: boolean
  toCheck: string[]
  similar: Followed[]
}

/** The names on screen: what was typed, else what is suggested. */
export function namesOf(label: LabelUse, draft: Draft, products: Followed[]): Names {
  const mine = draft.label === label.label ? draft : { label: label.label }
  const product = mine.product ?? label.product
  const known = products.find((p) => fold(p.product) === fold(product))
  const typed = mine.product !== undefined
  // While typing, the products that start with the same word, or with what is typed so far.
  const near = (p: Followed) => fold(p.product).startsWith(fold(product)) || firstWord(p.product) === firstWord(product)
  return {
    product,
    family: known ? known.family : (mine.family ?? label.family),
    known: known !== undefined,
    toCheck: typed ? [] : label.toCheck,
    similar: typed && fold(product) !== '' ? products.filter((p) => p !== known && near(p)) : label.similar.filter((p) => fold(p.product) !== fold(product)),
  }
}

/** The label to sort: the one asked for while it waits, else the most bought. */
export const currentLabel = (labels: LabelUse[], asked: string | null) => labels.find((l) => l.label === asked) ?? labels[0]

/** Labels sorted by one tap, at most. */
const batchSize = 10

/** Both names are suggested and no word is to check. */
export const isReady = (l: LabelUse) => l.product !== '' && l.family !== '' && l.toCheck.length === 0

/** The next labels to sort together, the most bought first. None when one is left. */
export function nextBatch(labels: LabelUse[], aside: ReadonlySet<string>): string[] {
  const ready = labels.filter((l) => isReady(l) && !aside.has(l.label))
  return ready.length < 2 ? [] : ready.slice(0, batchSize).map((l) => l.label)
}

/** The batch on screen: it does not change with the data, except for the labels sorted meanwhile. */
export const stillWaiting = (batch: string[], labels: LabelUse[]) =>
  batch.flatMap((name) => labels.find((l) => l.label === name) ?? [])
