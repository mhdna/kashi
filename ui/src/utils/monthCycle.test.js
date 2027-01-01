import { describe, expect, it } from 'vitest'
import { ymd } from './dates'
import { cycleBounds } from './monthCycle'

const d = key => new Date(`${key}T12:00:00`)

describe('cycleBounds', () => {
  it('the reported case: 25th to 25th on 1 January, this one and the last', () => {
    expect(cycleBounds(25, d('2027-01-01'))).toEqual({ from: '2026-12-25', to: '2027-01-24' })
    expect(cycleBounds(25, d('2027-01-01'), -1)).toEqual({ from: '2026-11-25', to: '2026-12-24' })
    expect(cycleBounds(25, d('2027-01-01'), -2)).toEqual({ from: '2026-10-25', to: '2026-11-24' })
  })

  it('the start day itself begins a new cycle, the day before ends one', () => {
    expect(cycleBounds(25, d('2026-12-25'))).toEqual({ from: '2026-12-25', to: '2027-01-24' })
    expect(cycleBounds(25, d('2026-12-24'))).toEqual({ from: '2026-11-25', to: '2026-12-24' })
  })

  it('day 1 is the calendar month', () => {
    expect(cycleBounds(1, d('2027-02-14'))).toEqual({ from: '2027-02-01', to: '2027-02-28' })
    expect(cycleBounds(1, d('2028-02-14'))).toEqual({ from: '2028-02-01', to: '2028-02-29' })
  })

  it('a day past the end of a short month starts on its last day', () => {
    expect(cycleBounds(31, d('2027-03-05'))).toEqual({ from: '2027-02-28', to: '2027-03-30' })
    expect(cycleBounds(31, d('2027-03-31'))).toEqual({ from: '2027-03-31', to: '2027-04-29' })
    expect(cycleBounds(30, d('2027-02-28'))).toEqual({ from: '2027-02-28', to: '2027-03-29' })
  })

  it('bad days fall back into 1 to 31', () => {
    expect(cycleBounds('', d('2027-01-10'))).toEqual(cycleBounds(1, d('2027-01-10')))
    expect(cycleBounds(99, d('2027-01-10'))).toEqual(cycleBounds(31, d('2027-01-10')))
  })

  it('over 20 years of days: cycles follow each other with no gap or overlap, and hold today', () => {
    for (const day of [1, 15, 25, 28, 29, 30, 31]) {
      let today = d('2020-01-01')
      for (let i = 0; i < 7300; i += 3) {
        const now = cycleBounds(day, today)
        const key = ymd(today)
        expect(now.from <= key && key <= now.to, `${day} ${key}`).toBe(true)
        const next = cycleBounds(day, today, 1)
        const after = new Date(`${now.to}T12:00:00`)
        after.setDate(after.getDate() + 1)
        expect(next.from, `${day} ${key}`).toBe(ymd(after))
        expect(cycleBounds(day, today, -1).to < now.from).toBe(true)
        today = new Date(today.getFullYear(), today.getMonth(), today.getDate() + 3, 12)
      }
    }
  })
})
