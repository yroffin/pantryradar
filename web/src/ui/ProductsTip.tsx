import { useId, useRef, useState, type FocusEvent, type MouseEvent, type PointerEvent, type ToggleEvent } from 'react'
import { t } from '../i18n'
import { tipPlace, type TipPlace } from './tipPlace'

/** The number of products of a family, on its jar, and the tip that names them. The browser's
 *  popover keeps one tip open at a time, and closes it on Escape or a tap elsewhere. */
export function ProductsTip({ family, products }: { family: string; products: { id: string; name: string }[] }) {
  const id = useId()
  const button = useRef<HTMLButtonElement>(null)
  const tip = useRef<HTMLDivElement>(null)
  const [place, setPlace] = useState<TipPlace>()
  // The mouse has just opened the tip: a click must not close it at once.
  const hovered = useRef(false)

  const isOpen = () => tip.current?.matches(':popover-open') ?? false
  const open = () => {
    if (!isOpen()) tip.current?.showPopover()
  }
  const close = () => {
    hovered.current = false
    if (isOpen()) tip.current?.hidePopover()
  }
  const onPointerEnter = (event: PointerEvent) => {
    if (event.pointerType !== 'mouse' || isOpen()) return
    open()
    hovered.current = true
  }
  const onPointerLeave = (event: PointerEvent) => {
    if (event.pointerType === 'mouse') close()
  }
  const onClick = (event: MouseEvent) => {
    if (hovered.current && isOpen()) event.preventDefault()
    hovered.current = false
  }
  // A tap gives the focus too, and opens by itself: only the keyboard opens here.
  const onFocus = (event: FocusEvent) => {
    if (event.target.matches(':focus-visible')) open()
  }
  const onBlur = (event: FocusEvent<HTMLElement>) => {
    if (event.relatedTarget && !event.currentTarget.contains(event.relatedTarget)) close()
  }
  const onBeforeToggle = (event: ToggleEvent) => {
    if (event.newState !== 'open' || !button.current) return
    const { clientWidth: width, clientHeight: height } = document.documentElement
    setPlace(tipPlace(button.current.getBoundingClientRect(), { width, height, scrollY: window.scrollY }))
  }
  // A long list is reached with the keyboard, to scroll it.
  const onToggle = () => {
    const box = tip.current
    if (box) box.tabIndex = box.scrollHeight > box.clientHeight ? 0 : -1
  }

  return (
    <div className="absolute top-11 lg:top-6 left-1/2 -translate-x-1/2" onPointerEnter={onPointerEnter} onPointerLeave={onPointerLeave} onBlur={onBlur}>
      <button
        ref={button} type="button" popoverTarget={id} aria-label={t.pantry.followedIn(family, products.length)}
        className="flex size-11 items-center justify-center rounded-full" onClick={onClick} onFocus={onFocus}
      >
        <span className="min-w-8 lg:min-w-6 lg:text-sm rounded-md bg-surface px-1.5 text-center font-semibold text-primary ring-2 ring-primary">{products.length}</span>
      </button>
      <div
        ref={tip} id={id} popover="auto" role="group" aria-label={t.pantry.followedIn(family, products.length)} tabIndex={-1} style={place}
        className="absolute inset-auto m-0 overflow-y-auto rounded-card bg-surface px-4 py-3 text-text ring-2 ring-primary ring-inset"
        onBeforeToggle={onBeforeToggle} onToggle={onToggle}
      >
        <p className="font-semibold">{t.pantry.followed(products.length)}</p>
        <ul>
          {products.map((p) => <li key={p.id} className="break-words">{p.name}</li>)}
        </ul>
      </div>
    </div>
  )
}
