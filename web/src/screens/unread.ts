import type { MailTrace } from '../api/client'

/** Why a mail gave no receipt, as told on screen. */
export type Why = 'signedOnly' | 'sender' | 'unchecked' | 'stranger' | 'noReceipt' | 'format' | 'several' | 'deposit' | 'line' | 'sum' | 'count' | 'notSale' | 'incomplete' | 'file' | 'other'

// The server gives its reasons in English. The first one that matches wins; unread.test.ts checks that the
// server still writes these words.
const reasons: [Exclude<Why, 'other'>, string[]][] = [
  ['signedOnly', ['signed by the shop, but without dmarc verdict']],
  ['sender', ['the sender is not authenticated']],
  ['unchecked', ['the mail was not checked by Gmail']],
  ['stranger', ['the sender is neither a known shop nor someone of the household']],
  ['noReceipt', ['no till receipt attached']],
  ['format', ['unknown receipt format', 'this mail of Super U holds the receipt of another shop', 'name of the shop not found']],
  ['several', ['several receipts in one mail']],
  ['deposit', ['deposits are not known yet']],
  ['line', ['unknown line ', 'weight without article', 'second weight of one article', 'no weight', 'weight of ', 'weight x price is not ', ', line %q']],
  ['sum', ['lines add up to ', 'payments add up to ', 'VAT of ']],
  ['count', ['pieces, the receipt says ']],
  ['notSale', ['this receipt is not a sale']],
  ['incomplete', ['number of lines not found', 'total or footer not found', 'articles or total not found', 'payments not found', 'no article', 'date or last line not found', 'number or date not found', 'date of the receipt', 'two dates: ']],
  ['file', ['the receipt is not base64', 'decode the receipt', 'the receipt is too big', 'the file is too big', 'content type: ', 'read attachments: ', 'pdftotext: ', 'read mail: ']],
]
/** Every text expected from the server. */
export const expected = reasons.flatMap(([, texts]) => texts)

export const whyOf = (error: string): Why =>
  reasons.find(([, texts]) => texts.some((text) => error.includes(text.replace('%q', '"'))))?.[0] ?? 'other'

/** What the reason holds: the line at fault, two numbers that differ, or the verdicts of Gmail. */
export interface Details {
  line?: string
  sums?: { lines: boolean; read: number; total: number }
  counts?: { lines: number; pieces: number; printedLines: number; printedPieces: number }
  verdicts?: { dmarc: string; dkim: string; spf: string }
}

export function detailsOf(error: string): Details {
  const line = /line ("(?:[^"\\]|\\.)*")$/.exec(error)?.[1]
  const sums = /^(lines|payments) add up to (-?\d+) cents, the total says (-?\d+)/.exec(error)
  const counts = /^read (\d+) lines and (\d+) pieces, the receipt says (\d+) and (\d+)/.exec(error)
  const verdicts = /\(dmarc=(\w+), dkim=(\w+), spf=(\w+)\)$/.exec(error)
  return {
    ...(line && { line: unquoted(line) }),
    ...(sums && { sums: { lines: sums[1] === 'lines', read: Number(sums[2]), total: Number(sums[3]) } }),
    ...(counts && { counts: { lines: Number(counts[1]), pieces: Number(counts[2]), printedLines: Number(counts[3]), printedPieces: Number(counts[4]) } }),
    ...(verdicts && { verdicts: { dmarc: verdicts[1] ?? '', dkim: verdicts[2] ?? '', spf: verdicts[3] ?? '' } }),
  }
}

/** Go quotes almost like JSON. What JSON does not know is shown as received. */
function unquoted(text: string): string {
  try {
    return String(JSON.parse(text))
  } catch {
    return text.slice(1, -1)
  }
}

/** The mails by reason, the most frequent first, each group newest first. */
export function byReason(mails: MailTrace[]): { why: Why; mails: MailTrace[] }[] {
  const groups = new Map<Why, MailTrace[]>()
  for (const m of mails) groups.set(whyOf(m.error), [...(groups.get(whyOf(m.error)) ?? []), m])
  const date = (m: MailTrace) => Date.parse(m.sentAt || m.at)
  return [...groups]
    .map(([why, all]) => ({ why, mails: all.sort((a, b) => date(b) - date(a)) }))
    .sort((a, b) => b.mails.length - a.mails.length)
}
