import { useRef, useState, type ReactNode } from 'react'
import { maxFiles } from '../api/client'
import { t } from '../i18n'
import { Button } from './kit'

/** A button that opens the file picker. `already`: how many files are there before those chosen. */
export function PickButton({ tone = 'primary', already = 0, onPick, children }: { tone?: 'primary' | 'plain'; already?: number; onPick: (files: File[]) => void; children: ReactNode }) {
  const input = useRef<HTMLInputElement>(null)
  const [tooMany, setTooMany] = useState(false)
  const pick = (files: File[]) => {
    const over = already + files.length > maxFiles
    setTooMany(over)
    if (!over && files.length > 0) onPick(files)
  }
  return (
    <>
      <input
        ref={input} type="file" multiple accept="application/pdf,.pdf" hidden
        onChange={(e) => { pick([...(e.target.files ?? [])]); e.target.value = '' }}
      />
      <Button tone={tone} onClick={() => input.current?.click()}>{children}</Button>
      <p role="alert" className="font-semibold text-alert empty:hidden">{tooMany && t.uploads.tooMany(maxFiles)}</p>
    </>
  )
}

/** On a computer, files can also be dropped here. A phone only has the button. */
export function DropZone({ onPick }: { onPick: (files: File[]) => void }) {
  const [over, setOver] = useState(false)
  const [tooMany, setTooMany] = useState(false)
  return (
    <div
      onDragOver={(e) => { e.preventDefault(); setOver(true) }}
      onDragLeave={() => setOver(false)}
      onDrop={(e) => {
        e.preventDefault()
        setOver(false)
        const files = [...e.dataTransfer.files]
        setTooMany(files.length > maxFiles)
        if (files.length > 0 && files.length <= maxFiles) onPick(files)
      }}
      className={`flex flex-1 flex-col items-start gap-3 lg:items-center lg:justify-center lg:rounded-card lg:border-2 lg:border-dashed lg:px-4 lg:py-5 lg:text-center ${over ? 'lg:border-primary lg:bg-muted' : 'lg:border-border'}`}
    >
      <p className="hidden text-text-muted lg:block">{t.uploads.drop}</p>
      <PickButton onPick={(files) => { setTooMany(false); onPick(files) }}>{t.uploads.pick}</PickButton>
      <p role="alert" className="font-semibold text-alert empty:hidden">{tooMany && t.uploads.tooMany(maxFiles)}</p>
      <p className="text-sm text-text-muted">{t.uploads.formats}</p>
    </div>
  )
}
