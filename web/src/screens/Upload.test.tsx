import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { ClientResponseError, type RecordModel } from 'pocketbase'
import type { ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { api, pb, type Receipt, type Uploaded } from '../api/client'
import { choose, chosenFiles } from '../api/uploads'
import { t } from '../i18n'
import { Analysis, Loaded, Upload, Validation } from './Upload'

const invoice: Receipt = {
  number: 'lefourgon-LF-20261012-1', purchasedAt: '2026-10-12T10:00:00Z', store: '', retailer: 'fourgon', banner: '', channel: '', totalCents: 1234,
  lineCount: 1, pieces: 2, invalidated: false, problem: '', departments: [],
}
const line = { department: '', label: 'Penne [350g] [Exemple]', cents: 1234, quantity: 2, weightGrams: 0, unitPriceCents: 617 }
const file = (state: Uploaded['state'], more: Partial<Uploaded> = {}): Uploaded => ({ state, reason: '', receipt: invoice, lines: [line], replaces: false, newLabels: [line.label], ...more })
const nothing: Receipt = { ...invoice, number: '', retailer: '' }
const results = [
  file('ready'), file('known'), file('refused', { reason: 'unknown line "Remise"', receipt: { ...invoice, number: '' } }), file('unknown', { receipt: nothing, lines: [], newLabels: [] }),
  file('ready', { receipt: { ...invoice, number: 'r-2', retailer: 'u', purchasedAt: '2026-11-03T17:00:00Z', totalCents: 200 }, replaces: true, newLabels: [line.label, 'RIZ'] }),
]
const files = ['a.pdf', 'b.pdf', 'c.pdf', 'd.pdf', 'e.pdf'].map((name) => ({ name, size: 2048 }))
const none = () => undefined
const show = (screen: ReactElement) =>
  renderToStaticMarkup(<QueryClientProvider client={new QueryClient()}><MemoryRouter>{screen}</MemoryRouter></QueryClientProvider>).replace(/[\u00a0\u202f]/g, ' ')

describe('the analysis', () => {
  const html = show(<Analysis files={files} results={results} onAdd={none} onNext={none} />)
  it('gives one state to each file, with what was read or why not', () => {
    expect(html).toContain('2 fichiers prêts sur 5')
    expect(html).toMatch(/a\.pdf<.*Facture Le Fourgon<.*N° LF-20261012-1, 12 octobre 2026, 1 ligne, 12,34 €<.*>Prêt</)
    expect(html).toMatch(/b\.pdf<.*>Déjà chargé<.*c\.pdf<.*« Remise »<.*>À écarter<.*d\.pdf<.*PDF reconnus.*>Format inconnu</)
  })
  it('says that nothing is loaded yet, and leads to the validation of the ready ones', () => {
    expect(html).toContain(t.uploads.analysed)
    expect(html).toContain('Vérifier les 2 fichiers')
  })
  it('stops there when no file is ready', () => {
    const stuck = show(<Analysis files={files} results={results.slice(1, 4)} onAdd={none} onNext={none} />)
    expect(stuck).toContain('Aucun fichier prêt')
    expect(stuck).not.toContain('Vérifier')
  })
})

describe('the validation', () => {
  const validation = (left: number[] = [], error: Error | null = null) =>
    show(<Validation results={results} left={new Set(left)} busy={false} error={error} onTick={none} onBack={none} onLoad={none} />)
  it('has only the ready files, all ticked', () => {
    expect(validation().match(/<input type="checkbox"[^>]*>/g)).toHaveLength(2)
    expect(validation().match(/checked=""/g)).toHaveLength(2)
    expect(validation()).toContain('Charger ces 2 achats')
  })
  it('loads only what stays ticked', () => {
    expect(validation([4])).toContain('Charger cet achat')
    expect(validation([0, 4])).toMatch(/<button[^>]*disabled=""[^>]*>Aucun achat coché/)
  })
  it('shows what will be written, and nothing to correct', () => {
    const html = validation()
    expect(html).toMatch(/N° LF-20261012-1, émise le 12 octobre 2026<.*1 ligne, prix TTC<.*Penne \[350g\] \[Exemple\]<.*12,34 €<.*2 × 6,17 €<.*Total<.*12,34 €<.*Jamais chargé<.*1 libellé à ranger/)
    expect(html).not.toMatch(/type="(text|number)"|<textarea/)
  })
  it('tells when a collection is running', () => {
    expect(validation([], new ClientResponseError({ status: 409 }))).toContain(t.uploads.busy)
    expect(validation([], new Error('x'))).not.toContain(t.uploads.busy)
  })
})

describe('what was loaded', () => {
  const html = show(<Loaded results={[file('loaded'), file('loaded', { ...results[4], state: 'loaded' }), file('known')]} again={none} />)
  it('is counted, with a link to each receipt', () => {
    expect(html).toContain('2 achats chargés')
    expect(html).toContain('14,34 € d’achats, du 12 octobre 2026 au 3 novembre 2026.')
    expect(html).toContain('href="/administration/tickets/lefourgon-LF-20261012-1"')
    expect(html).toContain('>Déjà chargé<')
  })
  it('leads to Ranger, each new label counted once', () => {
    expect(html).toMatch(/href="\/ranger"[^>]*>Ranger 2 libellés</)
    expect(show(<Loaded results={[file('loaded', { newLabels: [] })]} again={none} />)).not.toContain('/ranger')
  })
})

describe('the files chosen', () => {
  afterEach(() => { choose([]); pb.authStore.clear(); vi.restoreAllMocks() })
  it('are asked for when there is none', () => { expect(show(<Upload />)).toMatch(/Déposer des fichiers<.*type="file" multiple=""/) })
  it('are forgotten when the person signs out', () => {
    pb.authStore.save('token', { id: 'u' } as RecordModel)
    choose([new File(['x'], 'a.pdf')])
    expect(chosenFiles().files).toHaveLength(1)
    pb.authStore.clear()
    expect(chosenFiles().files).toHaveLength(0)
  })
  it('are sent in order without their names, one too big not at all', async () => {
    const send = vi.spyOn(pb, 'send').mockResolvedValue([])
    const read = await api.analyse([new File(['small'], 'my name.pdf'), new File([new Uint8Array(6 * 1024 * 1024)], 'b.pdf')])
    const sent = (send.mock.calls[0]?.[1].body as FormData).getAll('files') as File[]
    expect(sent.map((f) => f.name).join()).not.toContain('my name')
    expect(sent.map((f) => f.size)).toEqual([5])
    expect(read[1]).toMatchObject({ state: 'refused', reason: 'the file is too big' })
  })
})
