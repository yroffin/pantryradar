import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import map from './StoreMap.tsx?raw'
import { Levelled } from './Level'

describe('the icon of a level', () => {
  it('stands before the text, for the eyes only', () => {
    const html = renderToStaticMarkup(<Levelled level="family">Nom de la famille</Levelled>)
    expect(html).toMatch(/<svg data-icon="family"[^>]*aria-hidden="true".*Nom de la famille/)
    expect(html).not.toContain('sr-only')
  })
  it('has a hidden word when the text does not tell the level', () => {
    const said = (['aisle', 'family', 'product', 'label'] as const).map((level) =>
      renderToStaticMarkup(<Levelled level={level} unsaid>x</Levelled>).replace(/<[^>]*>/g, ''))
    expect(said).toEqual(['Rayon x', 'Famille x', 'Produit x', 'Libellé x'])
  })
  it('is on the aisles and the families of the map, not on its crates nor its products', () => {
    expect(map).toContain('{aisle ? <Levelled level="aisle"')
    expect(map.match(/<Levelled level="(\w+)"/g)).toEqual(['<Levelled level="aisle"', '<Levelled level="family"'])
  })
})
