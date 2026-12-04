import { describe, expect, it } from 'vitest'
import { groupByPerson, matchesSearch, NO_CLIENT, personKey, presetRange, reportTables, summarize } from './onAccount'
// What kashi's API really sends (TestOnAccountReportPeriod).
import api from './testdata/on_account_report.json'

describe('groupByPerson', () => {
  it('the reported period: Maya owes two sales, Omar one, a walk-in one', () => {
    const people = groupByPerson(api.sales)
    expect(people.map(p => [p.name, p.sales.length, p.total])).toEqual([
      ['Maya Haddad', 2, 8500],
      ['Omar Khoury', 1, 3000],
      ['', 1, 1500],
    ])
    expect(people[2].key).toBe(NO_CLIENT)
    expect(people[0].phone).toBe('+961 70 123 456')
    expect(people.reduce((s, p) => s + p.total, 0)).toBe(api.total)
  })

  it('empty, one and many', () => {
    expect(groupByPerson([])).toEqual([])
    expect(groupByPerson()).toEqual([])
    expect(groupByPerson([api.sales[0]])).toHaveLength(1)
  })

  it('keeps each person\'s sales oldest first whatever the order sent', () => {
    const people = groupByPerson(api.sales.toReversed())
    const maya = people.find(p => p.name === 'Maya Haddad')
    expect(maya.sales.map(s => s.id)).toEqual([1, 3])
  })

  it('a client is one person even if renamed between sales', () => {
    const sales = [{ ...api.sales[0], client_name: 'Maya' }, api.sales[2]]
    expect(groupByPerson(sales)).toHaveLength(1)
    expect(personKey(api.sales[1])).toBe(NO_CLIENT)
    expect(personKey(api.sales[0])).toBe('c6')
  })
})

describe('summarize', () => {
  const people = groupByPerson(api.sales)

  it('everyone in', () => {
    expect(summarize(people)).toEqual({ total: 13_000, sales: 4, people: 3, excludedTotal: 0, excludedPeople: 0 })
  })

  it('leaving Maya out moves her balance to the left-out total', () => {
    expect(summarize(people, new Set(['c6']))).toEqual({ total: 4500, sales: 2, people: 2, excludedTotal: 8500, excludedPeople: 1 })
  })

  it('everyone out', () => {
    const all = new Set(people.map(p => p.key))
    expect(summarize(people, all)).toMatchObject({ total: 0, sales: 0, people: 0, excludedTotal: 13_000, excludedPeople: 3 })
  })

  it('an unknown key changes nothing', () => {
    expect(summarize(people, new Set(['c999'])).total).toBe(13_000)
  })

  it('randomized: in + out always equals every sale, and in equals the people kept', () => {
    let seed = 1
    const rnd = n => { seed = (seed * 16_807) % 2_147_483_647; return seed % n }
    for (let run = 0; run < 400; run++) {
      const sales = Array.from({ length: rnd(40) }, (_, i) => ({
        id: i + 1, occurred_at: `2026-11-${String(1 + rnd(28)).padStart(2, '0')}T10:00:00+02:00`,
        client_id: rnd(6), client_name: `P${rnd(6)}`, client_phone: '', on_account: rnd(100_000) - 5000, grand_total: 0,
      }))
      const ppl = groupByPerson(sales)
      const out = new Set(ppl.filter(() => rnd(2)).map(p => p.key))
      const sum = summarize(ppl, out)
      const all = sales.reduce((s, x) => s + x.on_account, 0)
      expect(sum.total + sum.excludedTotal).toBe(all)
      expect(sum.people + sum.excludedPeople).toBe(ppl.length)
      const keptSales = sales.filter(s => !out.has(personKey(s)))
      expect(sum.total).toBe(keptSales.reduce((s, x) => s + x.on_account, 0))
      expect(sum.sales).toBe(keptSales.length)
    }
  })
})

describe('matchesSearch', () => {
  const maya = { name: 'Maya Haddad', phone: '+961 70 123 456' }
  it.each([
    ['', true], ['  ', true], ['maya', true], ['HADDAD', true], ['70123', true], ['70 123 456', true],
    ['+961 70-123', true], ['omar', false], ['555', false], ['maya 3', false],
  ])('%j -> %s', (q, want) => {
    expect(matchesSearch(maya, q)).toBe(want)
  })
  it('a walk-in has no name or phone', () => {
    expect(matchesSearch({ name: '', phone: '' }, '7')).toBe(false)
  })
})

describe('presetRange', () => {
  const today = new Date(2026, 11, 4, 15, 0)
  it.each([
    ['cycle', '2026-11-26', '2026-12-03'],
    ['yesterday', '2026-12-03', '2026-12-03'],
    ['week', '2026-11-27', '2026-12-03'],
    ['month', '2026-12-01', '2026-12-04'],
    ['last-month', '2026-11-01', '2026-11-30'],
    ['all', '', ''],
  ])('%s', (preset, from, to) => {
    expect(presetRange(preset, today)).toEqual({ from, to })
  })
  it('crosses the year in January', () => {
    expect(presetRange('cycle', new Date(2027, 0, 1))).toEqual({ from: '2026-12-26', to: '2026-12-31' })
    expect(presetRange('last-month', new Date(2027, 0, 10))).toEqual({ from: '2026-12-01', to: '2026-12-31' })
  })
  it('unknown preset', () => {
    expect(presetRange('nope', today)).toBeNull()
  })
})

describe('reportTables', () => {
  const people = groupByPerson(api.sales)
  const opts = { money: c => `$${(c / 100).toFixed(2)}`, date: s => s.slice(0, 10), noClient: 'No client' }

  it('a summary of the people kept, then each one\'s sales', () => {
    const tables = reportTables(people, new Set(['c7']), opts)
    expect(tables[0].rows).toEqual([
      ['Maya Haddad', '+961 70 123 456', '2', '$85.00'],
      ['No client', '', '1', '$15.00'],
    ])
    expect(tables[0].total).toEqual(['Total', '', '3', '$100.00'])
    expect(tables.map(t => t.title)).toEqual(['Clients', 'Maya Haddad: $85.00', 'No client: $15.00'])
    expect(tables[1].rows[0]).toEqual(['2026-11-26', 'SA/HR/2026/01', 'Hara', 'Rana Haddad', '$100.00', '$60.00'])
  })

  it('everyone left out: an empty summary', () => {
    const tables = reportTables(people, new Set(people.map(p => p.key)), opts)
    expect(tables).toHaveLength(1)
    expect(tables[0].rows).toEqual([])
    expect(tables[0].total).toEqual(['Total', '', '0', '$0.00'])
  })

  it('labels go through t', () => {
    const tables = reportTables(people, new Set(), { ...opts, t: s => `fr:${s}` })
    expect(tables[0].title).toBe('fr:Clients')
    expect(tables[0].columns[0].title).toBe('fr:Name')
  })

  it('nothing in long dashes or dots', () => {
    const text = JSON.stringify(reportTables(people, new Set(), opts))
    expect(text).not.toMatch(/[–—·•]/)
  })
})
