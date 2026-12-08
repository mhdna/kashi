import { describe, expect, it } from 'vitest'
import { emptyReminder, MAX_LOGO_BYTES, parseReminder, readLogo, reminderJSON } from './paymentReminder'

const stored = '{"enabled":true,"logo":"data:image/png;base64,AAAA","badge":"CANCELLATION WARNING","title":"VPS hosting","subtitle":"2 months unpaid: $80","message":"Past due since 01/11/2026","lock_seconds":15,"print_delay_seconds":5,"stop_date":"2027-01-15"}'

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
    expect(JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, lock_seconds: '' })).lock_seconds).toBe(1)
    expect(JSON.parse(reminderJSON({ ...emptyReminder(), enabled: true, lock_seconds: 'x', print_delay_seconds: 99 }))).toMatchObject({ lock_seconds: 5, print_delay_seconds: 30 })
  })

  it('takes a small image as a data URL and refuses the rest', async () => {
    const png = new File([new Uint8Array([137, 80, 78, 71])], 'logo.png', { type: 'image/png' })
    expect(await readLogo(png)).toMatch(/^data:image\/png;base64,/)
    await expect(readLogo(new File(['x'], 'a.txt', { type: 'text/plain' }))).rejects.toThrow('Pick an image file')
    const big = new File([new Uint8Array(MAX_LOGO_BYTES)], 'big.png', { type: 'image/png' })
    await expect(readLogo(big)).rejects.toThrow('too big')
  })
})
