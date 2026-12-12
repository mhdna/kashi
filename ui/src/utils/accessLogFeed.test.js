import { describe, expect, it } from 'vitest'
import { appendPage, DAY_RANGES, dayRange, dayTitle, feedQuery, groupByDay } from './accessLog'

const now = new Date(2026, 11, 10, 20, 0) // 10 December 2026, local time

describe('day ranges', () => {
  it('each pick stands for the right days', () => {
    expect(dayRange('all', now)).toEqual({ from: '', to: '' })
    expect(dayRange('today', now)).toEqual({ from: '2026-12-10', to: '2026-12-10' })
    expect(dayRange('yesterday', now)).toEqual({ from: '2026-12-09', to: '2026-12-09' })
    expect(dayRange('week', now)).toEqual({ from: '2026-12-04', to: '2026-12-10' })
    expect(dayRange('month', now)).toEqual({ from: '2026-11-11', to: '2026-12-10' })
    expect(dayRange('thisMonth', now)).toEqual({ from: '2026-12-01', to: '2026-12-10' })
    expect(dayRange('nonsense', now)).toEqual({ from: '', to: '' })
  })

  it('crosses months and years', () => {
    const jan1 = new Date(2027, 0, 1, 9)
    expect(dayRange('yesterday', jan1)).toEqual({ from: '2026-12-31', to: '2026-12-31' })
    expect(dayRange('week', jan1)).toEqual({ from: '2026-12-26', to: '2027-01-01' })
    expect(dayRange('thisMonth', jan1)).toEqual({ from: '2027-01-01', to: '2027-01-01' })
  })

  it('a custom range keeps either end open and swaps a reversed one', () => {
    expect(dayRange('custom', now, {})).toEqual({ from: '', to: '' })
    expect(dayRange('custom', now, { from: '2026-12-01' })).toEqual({ from: '2026-12-01', to: '' })
    expect(dayRange('custom', now, { to: '2026-12-01' })).toEqual({ from: '', to: '2026-12-01' })
    expect(dayRange('custom', now, { from: '2026-12-08', to: '2026-12-01' })).toEqual({ from: '2026-12-01', to: '2026-12-08' })
  })

  it('every pick in the menu has a from no later than its to', () => {
    for (const pick of DAY_RANGES) {
      const { from, to } = dayRange(pick, now, { from: '2026-12-03', to: '2026-12-02' })
      if (from && to) {expect(from <= to).toBe(true)}
    }
  })
})

describe('day titles', () => {
  it('today, yesterday, then the date', () => {
    expect(dayTitle('2026-12-10', now)).toEqual({ key: 'Today', params: {} })
    expect(dayTitle('2026-12-09', now)).toEqual({ key: 'Yesterday', params: {} })
    expect(dayTitle('2026-11-30', now)).toEqual({ key: '{date}', params: { date: '30/11/2026' } })
    expect(dayTitle('', now)).toEqual({ key: 'Unknown day', params: {} })
  })
})

describe('grouping and pages', () => {
  it('groups consecutive rows by day, in order', () => {
    const rows = [{ id: 1, day: 'b' }, { id: 2, day: 'b' }, { id: 3, day: 'a' }]
    expect(groupByDay(rows)).toEqual([{ day: 'b', rows: rows.slice(0, 2) }, { day: 'a', rows: [rows[2]] }])
    expect(groupByDay([])).toEqual([])
    expect(groupByDay(null)).toEqual([])
  })

  it('random feeds: groups hold every row once, in order, one group per run of a day', () => {
    let seed = 9
    const rnd = n => { seed = (seed * 16_807) % 2_147_483_647; return seed % n }
    for (let round = 0; round < 300; round++) {
      const rows = []
      let day = 30
      for (let i = 0; i < rnd(80); i++) {
        if (rnd(4) === 0) {day -= 1 + rnd(3)}
        rows.push({ id: i, day: `2026-12-${String(day).padStart(2, '0')}` })
      }
      const groups = groupByDay(rows)
      expect(groups.flatMap(g => g.rows)).toEqual(rows)
      expect(new Set(groups.map(g => g.day)).size).toBe(groups.length)
      for (const g of groups) {expect(g.rows.every(r => r.day === g.day)).toBe(true)}
    }
  })

  it('a new page adds only entries not shown yet', () => {
    expect(appendPage([{ id: 1 }, { id: 2 }], [{ id: 2 }, { id: 3 }])).toEqual([{ id: 1 }, { id: 2 }, { id: 3 }])
    expect(appendPage([], null)).toEqual([])
  })

  it('builds the feed query', () => {
    expect(feedQuery({ branchId: 3 })).toBe('branch_id=3&filter=all&page_size=60')
    expect(feedQuery({ branchId: 3, filter: 'staff', from: '2026-12-01', to: '2026-12-10', search: '  roula ', next: { day: '2026-12-05', entry: 77 }, pageSize: 20 }))
      .toBe('branch_id=3&filter=staff&page_size=20&from_day=2026-12-01&to_day=2026-12-10&q=roula&before_day=2026-12-05&before_entry=77')
    expect(feedQuery({ branchId: 3, search: '   ' })).not.toContain('q=')
  })
})
