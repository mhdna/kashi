import { describe, expect, it } from 'vitest'
import { emptyReminder, MAX_LOGO_BYTES, monthsDue, parseReminder, readLogo, reminderJSON, syncRowLine, unpaidLine } from './paymentReminder'

const stored = '{"enabled":true,"logo":"data:image/png;base64,AAAA","badge":"CANCELLATION WARNING","title":"VPS hosting","subtitle":"2 months unpaid: $80","message":"Past due since 01/11/2026","lock_seconds":15,"print_delay_seconds":5,"stop_date":"2027-01-15","unpaid_since":"2026-11-02","amount_due_cents":4148}'

describe('payment reminder', () => {
  it('round-trips the stored card', () => {
    expect(reminderJSON(parseReminder(stored))).toBe(stored)
  })

  it('reads anything odd as a fresh, off card', () => {
    for (const raw of [undefined, null, '', 'not json', '"x"', 'null', '5']) {
      expect(parseReminder(raw)).toEqual(emptyReminder())
    }
    expect(parseReminder('{"enabled":"yes","lock_seconds":"9"}')).toEqual(emptyReminder())
  })

  it('sends nothing when off, so a branch that paid is clean', () => {
    expect(reminderJSON({ ...parseReminder(stored), enabled: false })).toBe('')
    expect(reminderJSON(null)).toBe('')
  })

  it('sends the unpaid-since date only as YYYY-MM-DD', () => {
    const on = (unpaid_since) => JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, unpaid_since })).unpaid_since
    expect(on('2026-11-02')).toBe('2026-11-02')
    expect(on('02/11/2026')).toBe('')
    expect(on(null)).toBe('')
    expect(parseReminder('{"enabled":true,"unpaid_since":"2026-11-02"}').unpaid_since).toBe('2026-11-02')
  })

  it('counts one more month due on every 13th, the way the till does', () => {
    const line = (unpaid_since, now) => unpaidLine({ subtitle: 'Unpaid: $41.82', unpaid_since }, now)
    expect(line('2026-11-02', new Date(2026, 10, 2))).toBe('1 month due')
    expect(line('2026-11-02', new Date(2026, 11, 9))).toBe('1 month due')
    expect(line('2026-11-02', new Date(2026, 11, 12))).toBe('1 month due')
    expect(line('2026-11-02', new Date(2026, 11, 13))).toBe('2 months due')
    expect(line('2026-11-02', new Date(2027, 0, 12))).toBe('2 months due')
    expect(line('2026-11-02', new Date(2027, 0, 13))).toBe('3 months due')
    expect(line('2026-11-20', new Date(2026, 11, 13))).toBe('1 month due')
    expect(line('', new Date(2026, 11, 13))).toBe('Unpaid: $41.82')
    expect(line('2027-01-01', new Date(2026, 11, 13))).toBe('Unpaid: $41.82')
    const iso = (d) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
    for (let i = 0; i < 300; i++) {
      const since = new Date(2026, 0, 1 + ((i * 37) % 700))
      const now = new Date(since.getFullYear(), since.getMonth(), since.getDate() + ((i * 53) % 500), 15)
      let n = 0
      for (const d = new Date(since); d <= now; d.setDate(d.getDate() + 1)) {if (d.getDate() === 13) {n++}}
      expect(monthsDue(iso(since), now)).toBe(Math.max(1, n))
    }
  })

  it('sends the amount due in whole cents, anything odd as none', () => {
    const on = (amount_due) => JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, amount_due })).amount_due_cents
    expect(on(41.48)).toBe(4148)
    expect(on(0.29)).toBe(29)
    expect(on(80)).toBe(8000)
    for (const bad of [0, -5, '', 'x', null]) {expect(on(bad)).toBe(0)}
    expect(parseReminder(stored).amount_due).toBe(41.48)
    expect(parseReminder('{"enabled":true,"amount_due_cents":-3}').amount_due).toBe(0)
  })

  it('keeps the amount off the checkout card, and leads the sync row with it', () => {
    const form = (unpaid_since) => ({ subtitle: 'Unpaid: $41.82', unpaid_since, amount_due: 41.48 })
    expect(unpaidLine(form('2026-11-02'), new Date(2026, 11, 13))).toBe('2 months due')
    expect(unpaidLine(form(''), new Date(2026, 11, 13))).toBe('Unpaid: $41.82')
    expect(syncRowLine(form('2026-11-02'), new Date(2026, 11, 13))).toBe('41.48$ (2 months due)')
    expect(syncRowLine(form('2026-11-02'), new Date(2026, 11, 9))).toBe('41.48$ (1 month due)')
    expect(syncRowLine(form(''), new Date(2026, 11, 13))).toBe('41.48$ due')
    expect(syncRowLine({ ...form('2026-11-02'), amount_due: 0 }, new Date(2026, 11, 13))).toBe('2 months due')
  })

  it('sends the stop date only as YYYY-MM-DD', () => {
    const on = (stop_date) => JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, stop_date })).stop_date
    expect(on('2027-01-15')).toBe('2027-01-15')
    expect(on('15/01/2027')).toBe('')
    expect(on(null)).toBe('')
    expect(on('')).toBe('')
  })

  it('keeps the seconds in the till\'s range and trims the texts', () => {
    const out = JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, title: '  VPS  ', lock_seconds: 500, print_delay_seconds: -4 }))
    expect(out).toMatchObject({ title: 'VPS', lock_seconds: 60, print_delay_seconds: 0 })
    expect(JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, lock_seconds: '' })).lock_seconds).toBe(10)
    expect(JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, lock_seconds: 5 })).lock_seconds).toBe(10)
    expect(JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, lock_seconds: 'x', print_delay_seconds: 99 }))).toMatchObject({ lock_seconds: 10, print_delay_seconds: 30 })
  })

  it('takes a small image as a data URL and refuses the rest', async () => {
    const png = new File([new Uint8Array([137, 80, 78, 71])], 'logo.png', { type: 'image/png' })
    expect(await readLogo(png)).toMatch(/^data:image\/png;base64,/)
    await expect(readLogo(new File(['x'], 'a.txt', { type: 'text/plain' }))).rejects.toThrow('Pick an image file')
    const big = new File([new Uint8Array(MAX_LOGO_BYTES)], 'big.png', { type: 'image/png' })
    await expect(readLogo(big)).rejects.toThrow('too big')
  })
})
