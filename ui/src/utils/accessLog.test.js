import { describe, expect, it } from 'vitest'
import { ACCESS_FILTERS, accessCounts, accessRow, accessRows, matchesFilter, methodLabel, shiftDay, today } from './accessLog'
import fixture from './testdata/access_log.json'

// The fixture is kashi's real answer, written by
// TestAccessLogStoresStaffAndVisitorsAndRepeatsAreNoOps: a linked staff
// member (twice), an ID nobody in kashi has, and a refused visitor whose
// picture arrived.
process.env.TZ = 'Asia/Beirut'

describe('accessRow on the real answer', () => {
  const rows = accessRows(fixture.entries)

  it('keeps the newest first order kashi sends', () => {
    expect(rows.map(r => r.deviceEntryId)).toEqual([16_825, 16_824, 16_823, 16_822])
  })

  it('shows kashi\'s name for a linked staff member', () => {
    expect(rows[3]).toMatchObject({
      time: '18:00:38', name: 'Mahdi Abbas', machineName: 'Mahdi A.', userId: '9',
      staff: true, linked: true, salespersonId: 41, refused: false, method: 'Face', door: 'A',
      picture: false, pictureWaiting: true,
    })
  })

  it('shows the machine\'s name for an ID kashi does not know', () => {
    expect(rows[1]).toMatchObject({ name: 'Not in kashi', userId: '77', staff: true, linked: false, salespersonId: null })
  })

  it('a refused visitor has no name, and its picture is ready', () => {
    expect(rows[2]).toMatchObject({ name: '', machineName: 'Visitor', userId: '', staff: false, refused: true, door: '', picture: true, pictureWaiting: false })
  })
})

describe('filters', () => {
  const entries = [
    { id: 1, device_user_id: '9', status: 0 },
    { id: 2, device_user_id: '9', status: 1 },
    { id: 3, device_user_id: '', status: 1 },
    { id: 4, device_user_id: '', status: 0 },
    { id: 5, device_user_id: '12', status: 0 },
  ]

  it.each([
    ['all', [1, 2, 3, 4, 5]],
    ['staff', [1, 2, 5]],
    ['visitors', [3, 4]],
    ['refused', [2, 3]],
    ['nonsense', [1, 2, 3, 4, 5]],
  ])('%s', (filter, ids) => {
    expect(accessRows(entries, filter).map(r => r.id)).toEqual(ids)
  })

  it('counts every filter, and they agree with the lists', () => {
    const counts = accessCounts(entries)
    expect(counts).toEqual({ all: 5, staff: 3, visitors: 2, refused: 2 })
    for (const f of ACCESS_FILTERS) {expect(accessRows(entries, f)).toHaveLength(counts[f])}
    expect(accessCounts(fixture.entries)).toEqual({ all: 4, staff: 3, visitors: 1, refused: 1 })
  })

  it('staff and visitors split every entry exactly once', () => {
    for (let n = 0; n < 200; n++) {
      const list = Array.from({ length: n % 23 }, (_, i) => ({ id: i, device_user_id: (i * n) % 3 ? String(i) : '', status: (i + n) % 2 }))
      const c = accessCounts(list)
      expect(c.staff + c.visitors).toBe(c.all)
      expect(c.refused).toBeLessThanOrEqual(c.all)
      for (const row of accessRows(list)) {expect(matchesFilter(row, 'staff')).toBe(!matchesFilter(row, 'visitors'))}
    }
  })

  it('no entries, or none loaded', () => {
    expect(accessRows([])).toEqual([])
    expect(accessRows(null)).toEqual([])
    expect(accessCounts(undefined)).toEqual({ all: 0, staff: 0, visitors: 0, refused: 0 })
  })
})

describe('methods, times and days', () => {
  it('names the machine\'s access types and leaves unknown ones', () => {
    expect(methodLabel(4)).toBe('Face')
    expect(methodLabel(3)).toBe('Card')
    expect(methodLabel(19)).toBe('Face and card')
    expect(methodLabel(99)).toBeNull()
  })

  it('a missing or bad time shows nothing', () => {
    expect(accessRow({ happened_at: { Time: '0001-01-01T00:00:00Z', Valid: false } }).time).toBe('')
    expect(accessRow({ happened_at: null }).time).toBe('')
    expect(accessRow({ happened_at: 'not a time' }).time).toBe('')
  })

  it('moves days across months and years', () => {
    expect(shiftDay('2026-12-10', -1)).toBe('2026-12-09')
    expect(shiftDay('2026-12-31', 1)).toBe('2027-01-01')
    expect(shiftDay('2026-03-01', -1)).toBe('2026-02-28')
    expect(shiftDay('2028-03-01', -1)).toBe('2028-02-29')
    expect(today(new Date(2026, 0, 5, 23, 59))).toBe('2026-01-05')
  })
})
