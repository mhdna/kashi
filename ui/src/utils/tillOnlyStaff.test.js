import { describe, expect, it } from 'vitest'
import { likelyMatch, tillOnlyStaffRows } from './tillOnlyStaff'

const people = [
  { id: 7, name: 'Ahmad Manager' },
  { id: 8, name: 'Elena Abboud' },
  { id: 9, name: 'Fatima Alloush' },
  { id: 10, name: 'Fatima Dor.' },
  { id: 11, name: 'Hawraa Yassine' },
]

describe('tillOnlyStaffRows', () => {
  it('lists every till\'s own records by name, with the till they are on', () => {
    const rows = tillOnlyStaffRows([
      { id: 3, name: 'TB till', reported_settings: { till_only_staff: [{ id: 4, name: 'Lama D', sales: 2 }, { id: 2, name: 'Ahmad Robaie', sales: 15 }] } },
      { id: 5, code: 'TB2', reported_settings: { till_only_staff: [{ id: 4, name: 'Elena Aboud', sales: 0 }] } },
    ])
    expect(rows).toEqual([
      { key: '3:2', registerId: 3, till: 'TB till', localId: 2, name: 'Ahmad Robaie', sales: 15 },
      { key: '5:4', registerId: 5, till: 'TB2', localId: 4, name: 'Elena Aboud', sales: 0 },
      { key: '3:4', registerId: 3, till: 'TB till', localId: 4, name: 'Lama D', sales: 2 },
    ])
  })

  it('skips tills that report nothing and anything malformed', () => {
    expect(tillOnlyStaffRows(undefined)).toEqual([])
    expect(tillOnlyStaffRows([{ id: 1 }, { id: 2, reported_settings: null }, { id: 3, reported_settings: { till_only_staff: 'x' } }])).toEqual([])
    expect(tillOnlyStaffRows([{ id: 1, reported_settings: { till_only_staff: [{ id: 0, name: 'x' }, { id: 'a' }, null, { id: 2.5 }] } }])).toEqual([])
  })
})

describe('likelyMatch', () => {
  it('finds the same name spelt with a letter doubled or not', () => {
    expect(likelyMatch('Elena Aboud', people)?.id).toBe(8)
    expect(likelyMatch('  hawraa   yassine ', people)?.id).toBe(11)
  })

  it('falls back to the only person with the same first name', () => {
    expect(likelyMatch('Ahmad Robaie', people)?.id).toBe(7)
  })

  it('guesses nothing when the first name is shared or unknown', () => {
    expect(likelyMatch('Fatima Dor', people)).toBeNull()
    expect(likelyMatch('Lama D', people)).toBeNull()
    expect(likelyMatch('', people)).toBeNull()
  })
})
