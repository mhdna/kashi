import { describe, expect, it } from 'vitest'
import { ACCESS_FILTERS, accessCounts, accessRow, accessRows, matchesFilter, methodLabel, shiftDay, tillStatus, tillStatuses, today } from './accessLog'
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

describe('tillStatus', () => {
  const base = { enabled: true, panel_password_set: true, last_entry_id: 9, waiting: 0, pictures_waiting: 0, read_error: '', send_error: '', last_read_at: '2026-12-11T10:05:00+02:00' }
  const at = '2026-12-11T08:05:01Z'
  const line = status => tillStatus({ code: 'CT', reported_at: at, status })

  it('reads the real answer: the till read the machine', () => {
    expect(tillStatuses(fixture.tills)).toEqual([
      { code: 'CT', tone: 'ok', key: '{code} read the machine at {at}.', params: { code: 'CT', at: '10/12 18:05' } },
    ])
  })

  it('says why nothing arrives, one reason at a time', () => {
    expect(tillStatus({ code: 'CT', reported_at: null, status: null }).key).toBe('{code} has not reported to kashi yet.')
    expect(line(null)).toMatchObject({ tone: 'error', key: '{code} runs a version that does not read the access log. Update it.' })
    expect(line({ ...base, enabled: false }).tone).toBe('muted')
    expect(line({ ...base, panel_password_set: false })).toMatchObject({ tone: 'error', key: '{code} has no panel password. Set it in Branch settings, Attendance, Secrets.' })
    expect(line({ ...base, read_error: 'the attendance machine refused the panel password' })).toEqual({
      code: 'CT', tone: 'error', key: '{code} could not read the machine: {error}', params: { code: 'CT', error: 'the attendance machine refused the panel password' },
    })
    expect(line({ ...base, send_error: 'kashi said 500' })).toMatchObject({ tone: 'error', params: { error: 'kashi said 500' } })
    expect(line({ ...base, last_read_at: '' }).key).toBe('{code} has not read the machine yet.')
    expect(line({ ...base, waiting: 3 })).toMatchObject({ tone: 'muted', params: { at: '11/12 10:05', n: 3 } })
    expect(line(base)).toMatchObject({ tone: 'ok', params: { at: '11/12 10:05' } })
  })

  it('a read error wins over a send error, and a missing password over both', () => {
    expect(line({ ...base, read_error: 'r', send_error: 's' }).params.error).toBe('r')
    expect(line({ ...base, panel_password_set: false, read_error: 'r' }).tone).toBe('error')
    expect(line({ ...base, panel_password_set: false, read_error: 'r' }).params.error).toBeUndefined()
  })

  it('takes no tills or junk without breaking', () => {
    expect(tillStatuses(undefined)).toEqual([])
    expect(tillStatuses([{ code: 'X' }])[0].tone).toBe('muted')
    expect(line({ ...base, last_read_at: 'nonsense' }).key).toBe('{code} has not read the machine yet.')
  })
})
