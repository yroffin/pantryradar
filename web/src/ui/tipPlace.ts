const margin = 8
const widest = 256
const highest = 240

export interface TipPlace {
  left: number
  width: number
  maxHeight: number
  /** Only one of the two is set: the tip hangs under its button, or stands on it. */
  top?: number
  bottom?: number
}

/** Where to open a tip, in the page, so that it stays on screen. It touches its button: the mouse
 *  can go from one to the other. */
export function tipPlace(
  button: { left: number; right: number; top: number; bottom: number },
  view: { width: number; height: number; scrollY: number },
): TipPlace {
  const width = Math.min(widest, view.width - 2 * margin)
  const centred = (button.left + button.right - width) / 2
  const left = Math.max(margin, Math.min(centred, view.width - margin - width))
  const under = view.height - button.bottom - margin
  const over = button.top - margin
  if (under >= highest || under >= over) {
    return { left, width, maxHeight: Math.min(highest, under), top: button.bottom + view.scrollY }
  }
  return { left, width, maxHeight: Math.min(highest, over), bottom: view.height - button.top - view.scrollY }
}
