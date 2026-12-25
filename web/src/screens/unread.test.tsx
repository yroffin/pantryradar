import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import type { MailTrace } from '../api/client'
import { t } from '../i18n'
import { Unreadable } from './Receipts'
import { byReason, detailsOf, expected, whyOf } from './unread'

const server = Object.entries(import.meta.glob<string>(['../../../internal/infrastructure/**/*.go', '../../../internal/application/*.go'], { query: '?raw', import: 'default', eager: true }))
  .filter(([path]) => !path.endsWith('_test.go')).map(([, source]) => source).join('\n')
const mail = (id: string, error: string, sentAt = ''): MailTrace => ({
  id, messageId: `<${id}>`, subject: sentAt && `Ticket ${id}`, sentAt, error, at: '2026-12-25T17:55:00Z', readerVersion: 5, retailer: '', banner: '', channel: 'shop_mail', kept: ['mail'],
})
const unsigned = 'signed by the shop, but without dmarc verdict (dmarc=none, dkim=pass, spf=pass)'

describe('the reason of an unreadable mail', () => {
  it.each(expected)('is still written by the server: %s', (text) => { expect(server).toContain(text) })
  it.each([
    [unsigned, 'signedOnly'], ['the sender is not authenticated (dmarc=fail, dkim=none, spf=pass)', 'sender'], ['the sender is not authenticated (dmarc)', 'sender'],
    ['unknown line "REMISE"', 'line'], ['2 x 3,00 is not 5,00, line "2 x 3,00"', 'line'], ['weight without article, line "x"', 'line'],
    ['lines add up to 1200 cents, the total says 1250', 'sum'], ['read 3 lines and 4 pieces, the receipt says 5 and 6', 'count'],
    ['no article', 'incomplete'], ['two dates: a and b', 'incomplete'], ['read attachments: too many levels', 'file'], ['something new', 'other'],
    ['deposits are not known yet, line "Consigne"', 'deposit'], ['VAT of 5.5% is 100 cents, the invoice says 101', 'sum'], ['the file is too big', 'file'],
  ])('%s is %s', (error, why) => { expect(whyOf(error)).toBe(why) })
  it('tells the line, the gap, the counts and the verdicts', () => {
    const told = (error: string) => t.receipts.details(detailsOf(error)).join().replace(/[\u00a0\u202f]/g, ' ')
    expect(told('unknown line "REMISE \\"2\\" -1,00"')).toBe('Ligne : « REMISE "2" -1,00 »')
    expect(told('lines add up to 1200 cents, the total says 1250')).toBe('Somme des lignes : 12,00 €, total imprimé : 12,50 €, écart : 0,50 €')
    expect(told('read 3 lines and 4 pieces, the receipt says 5 and 6')).toBe('Lu : 3 lignes, 4 articles. Imprimé : 5 lignes, 6 articles.')
    expect(told(unsigned)).toBe('Contrôles de Gmail : DMARC absent, signature de l’expéditeur (DKIM) valide, SPF valide')
    expect(told('something new')).toBe('')
  })
})

describe('the unreadable mails', () => {
  const mails = [mail('a', 'unknown line "X"'), mail('b', unsigned, '2026-01-02T10:00:00Z'), mail('c', unsigned, '2026-03-02T10:00:00Z')]
  it('are grouped by reason, the most frequent first, the newest mail first', () => {
    expect(byReason(mails).map((g) => [g.why, g.mails.map((m) => m.id)])).toEqual([['signedOnly', ['c', 'b']], ['line', ['a']]])
  })
  it('show what to do, the subject, the date and the message received', () => {
    const html = renderToStaticMarkup(<Unreadable mails={mails} />)
    for (const text of ['3 mails illisibles', 'sans verdict DMARC (2)', 'ACCEPT_WITHOUT_DMARC=1', 'Voir les 2 mails', 'Voir le mail', 'Ticket c', 'Envoyé le 2 mars 2026', 'Mail sans objet connu', unsigned]) {
      expect(html).toContain(text)
    }
  })
})
