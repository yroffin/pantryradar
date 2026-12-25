import { ClientResponseError } from 'pocketbase'
import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import type { Aisle, PantryShelf, StockProposal } from '../api/client'
import { t } from '../i18n'
import { drawPlan } from './plan'
import { Stock } from './Stock'
import { aislesToChoose, chosenOf, groupsOf, noChoice, preview, type Choices } from './stocking'

const family = (name: string, otherAisle = '') => ({ itemId: name, name, otherAisle })
const cellar: Aisle = { id: 'c', name: 'cave', column: 0, rank: 0 }
const proposal: StockProposal = {
  aisles: [
    { ...cellar, families: [family('bulles')] },
    { id: '', name: 'épicerie', column: 1, rank: 0, families: [family('riz'), family('olives', 'poissonnerie')] },
    { id: '', name: 'surgelés', column: 2, rank: 0, families: [family('pizza')] },
    { id: '', name: 'entretien', column: 3, rank: 0, families: [family('lessive')] },
    { id: '', name: 'animaux', column: 3, rank: 1, families: [family('litière')] },
  ],
  unknown: [family('mystère')],
}
const choose = (left: string[], aisles: Choices['aisles'] = {}): Choices => ({ left: new Set(left), aisles })
const told = (choices: Choices, aisles = [cellar]) =>
  chosenOf(groupsOf(proposal, aisles, choices), choices).map((a) => `${a.name} ${a.column}/${a.rank} ${a.id || 'new'}: ${a.itemIds.join(' ')}`)
const shelf = (name: string, at: Partial<PantryShelf> = {}): PantryShelf => ({
  item: { id: name, name, kind: 'cyclic', manualDays: 0 }, status: 'ok', unitDays: 0, daysLeft: 0, level: 0, lastPurchase: '', purchases: 1,
  onList: false, review: false, products: [], department: 'X', aisleId: '', aisle: '', placed: false, ...at,
})

describe('what is chosen in the proposal', () => {
  it('is everything at first', () => {
    expect(told(noChoice)).toEqual([
      'cave 0/0 c: bulles', 'épicerie 1/0 new: olives riz', 'surgelés 2/0 new: pizza', 'entretien 3/0 new: lessive', 'animaux 3/1 new: litière',
    ])
  })
  it('leaves out what is unticked, with the aisles left empty and their place', () => {
    expect(told(choose(['pizza', 'lessive', 'riz']))).toEqual(['cave 0/0 c: bulles', 'épicerie 1/0 new: olives', 'animaux 2/0 new: litière'])
    expect(told(choose(['bulles', 'olives', 'riz', 'pizza', 'lessive', 'litière']))).toEqual([])
  })
  it('follows the aisle chosen, there or to create', () => {
    expect(told(choose([], { riz: 'cave', pizza: 'épicerie' }))).toEqual([
      'cave 0/0 c: bulles riz', 'épicerie 1/0 new: olives pizza', 'entretien 2/0 new: lessive', 'animaux 2/1 new: litière',
    ])
  })
  it('survives an aisle created or deleted meanwhile', () => {
    const made = { id: 'e', name: 'Epicerie', column: 4, rank: 0 }
    expect(aislesToChoose(proposal, [cellar, made]).map((a) => a.name)).toEqual(['cave', 'Epicerie', 'surgelés', 'entretien', 'animaux'])
    expect(told(choose([], { pizza: 'épicerie', riz: 'gone' }), [cellar, made])[1]).toBe('Epicerie 4/0 e: olives pizza riz')
  })
})

it('draws the shop as it would be, and leaves the rest where it is', () => {
  const shelves = [shelf('rosé', { aisleId: 'c', aisle: 'cave', placed: true }), ...['bulles', 'riz', 'olives', 'pizza', 'lessive', 'litière', 'mystère'].map((n) => shelf(n))]
  const choices = choose(['pizza'])
  const next = preview([cellar], shelves, chosenOf(groupsOf(proposal, [cellar], choices), choices))
  const plan = drawPlan(next.aisles, next.shelves)
  expect(plan.blocks.map((b) => [b.id, ...b.bays.map((bay) => bay.shelf.item.name)])).toEqual([
    ['c', 'bulles', 'rosé'], ['new:épicerie', 'olives', 'riz'], ['new:entretien', 'lessive'], ['new:animaux', 'litière'], ['crate:X', 'mystère', 'pizza'],
  ])
  expect([...next.coming.created]).toEqual(['new:épicerie', 'new:entretien', 'new:animaux'])
  expect(next.coming.receiving.has('c')).toBe(true)
  expect(next.coming.families.has('rosé')).toBe(false)
  expect(shelves[1]?.aisleId).toBe('')
})

describe('the panel of the proposal', () => {
  const panel = (choices = noChoice, error: unknown = null, given = proposal) => renderToStaticMarkup(
    <Stock proposal={given} aisles={[cellar]} choices={choices} busy={false} error={error} onChange={() => {}} onAccept={() => {}} />,
  )
  const refused = (response: object) => new ClientResponseError({ status: 409, response })
  it('counts what the button would place', () => {
    expect(panel()).toContain('6 familles dans 5 rayons')
    expect(panel()).toMatch(/<button[^>]*>Mettre 6 familles en rayon</)
    expect(panel(choose(['pizza']))).toMatch(/<button[^>]*>Mettre 5 familles en rayon</)
    expect(panel(choose(['bulles', 'olives', 'riz', 'pizza', 'lessive', 'litière']))).toMatch(/disabled=""[^>]*>Mettre 0 famille en rayon</)
  })
  it('shows what to check at once, with both aisles', () => {
    const html = panel()
    expect(html).toContain('À vérifier')
    expect(html).toContain('Le ticket dit : Poissonnerie')
    expect(html).toMatch(/aria-label="Rayon de « olives »".*<option value="épicerie" selected="">Épicerie</)
    expect(html).not.toContain('Rayon de « riz »') // its aisle is folded
  })
  it('says in a word which aisles are new, and lists what nothing places', () => {
    expect(panel().match(/>nouveau</g)).toHaveLength(4)
    expect(panel()).toMatch(/À placer vous-même.*>1</)
    expect(panel(noChoice, null, { ...proposal, unknown: [] })).not.toContain('À placer vous-même')
  })
  it('names what was refused', () => {
    expect(panel(noChoice, refused({ moved: 'bulles' }))).toContain('« bulles » a déjà été placée ailleurs. Rien n’a été enregistré.')
    expect(panel(noChoice, refused({ taken: 'épicerie' }))).toContain('Le rayon « épicerie » existe déjà.')
    expect(panel(noChoice, new Error('offline'))).toContain(t.actionFailed)
  })
})

it('tells why there is nothing to place', () => {
  expect([0, 1, 17].map(t.stock.nothing)).toEqual([
    'Aucune famille n’attend dans la réserve.', 'La famille de la réserve est à placer vous-même.', 'Les 17 familles de la réserve sont à placer vous-même.',
  ])
})
