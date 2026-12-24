import { describe, expect, it } from 'vitest'
import { tipPlace } from './tipPlace'

const view = { width: 390, height: 800, scrollY: 100 }
const button = (left: number, top: number) => ({ left, right: left + 44, top, bottom: top + 44 })

describe('the place of a tip', () => {
  it('stays on screen for a jar at either edge', () => {
    for (const left of [0, 56, 173, 290, 346]) {
      const place = tipPlace(button(left, 200), view)
      expect(place.left).toBeGreaterThanOrEqual(8)
      expect(place.left + place.width).toBeLessThanOrEqual(382)
    }
  })
  it('hangs under its button, and stands on it at the bottom of the screen', () => {
    expect(tipPlace(button(173, 200), view)).toEqual({ left: 67, width: 256, maxHeight: 240, top: 344 })
    expect(tipPlace(button(173, 700), view)).toEqual({ left: 67, width: 256, maxHeight: 240, bottom: 0 })
  })
  it('shrinks to a small screen', () => {
    const place = tipPlace(button(100, 100), { width: 240, height: 260, scrollY: 0 })
    expect(place).toEqual({ left: 8, width: 224, maxHeight: 108, top: 144 })
  })
})
