import type { ReactNode } from 'react'

export const chip = 'flex min-h-11 items-center rounded-full px-4 ring-1 ring-border ring-inset peer-checked:bg-highlight peer-checked:text-on-highlight peer-checked:font-semibold peer-checked:ring-primary peer-focus-visible:outline-3 peer-focus-visible:outline-primary'

/** One product among those of the family. The legend is given by the caller. */
export function ProductChoice({ name, products, chosen, choose, disabled = false, listClass = '', children }: {
  name: string; products: { id: string; name: string }[]; chosen: string; choose: (id: string) => void
  disabled?: boolean; listClass?: string; children: ReactNode
}) {
  return (
    <fieldset disabled={disabled} className="min-w-0">
      {children}
      <div className={`flex flex-wrap gap-2 ${listClass}`}>
        {products.map((p) => (
          // Relative: the hidden radio stays with its chip when the list scrolls.
          <label key={p.id} className="relative max-w-full cursor-pointer">
            <input type="radio" name={name} className="peer sr-only" checked={p.id === chosen} onChange={() => choose(p.id)} />
            <span className={chip}>{p.name}</span>
          </label>
        ))}
      </div>
    </fieldset>
  )
}
