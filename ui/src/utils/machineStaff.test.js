import { describe, expect, it } from 'vitest'
import { machineStaffIndex, machineStaffLine } from './machineStaff'

const rama = { attendance_user_id: '210', is_active: true }
const reg = (code, at, list) => ({ code, reported_settings_at: at, reported_settings: list === undefined ? {} : { attendance_staff: list } })

describe('machineStaffIndex', () => {
  it('is null when no till reports staff', () => {
    expect(machineStaffIndex([])).toBeNull()
    expect(machineStaffIndex(null)).toBeNull()
    expect(machineStaffIndex([reg('CT', '2026-12-12T10:00:00Z'), { code: 'CT2', reported_settings: null }])).toBeNull()
  })
  it('keeps the newest report', () => {
    const idx = machineStaffIndex([
      reg('CT2', '2026-11-30T10:00:00Z', [{ attendance_user_id: '210', up_to_date: true }]),
      reg('CT', '2026-12-12T10:00:00Z', [{ attendance_user_id: ' 210 ', error: 'refused' }]),
    ])
    expect(idx.code).toBe('CT')
    expect(idx.byId.get('210').error).toBe('refused')
  })
})

describe('machineStaffLine', () => {
  const idx = list => machineStaffIndex([reg('CT', '2026-12-12T10:00:00Z', list)])
  it('shows why Rama is not on the machine', () => {
    const line = machineStaffLine(idx([{ attendance_user_id: '210', on_machine: false, up_to_date: false, error: 'the attendance machine could not use the photo (it needs one clear face)' }]), rama)
    expect(line).toEqual({ tone: 'error', key: 'Not on the attendance machine: {error}', params: { error: 'the attendance machine could not use the photo (it needs one clear face)' } })
  })
  it('says not updated when an older version is on the machine', () => {
    expect(machineStaffLine(idx([{ attendance_user_id: '210', on_machine: true, error: 'x' }]), rama).key).toBe('Not updated on the attendance machine: {error}')
  })
  it('on the machine, being written, waiting', () => {
    expect(machineStaffLine(idx([{ attendance_user_id: '210', up_to_date: true }]), rama)).toEqual({ tone: 'muted', key: 'On the attendance machine', params: {} })
    expect(machineStaffLine(idx([{ attendance_user_id: '210' }]), rama).key).toBe('Being written to the attendance machine')
    expect(machineStaffLine(idx([]), rama)).toEqual({ tone: 'muted', key: 'Waiting for the till {code}', params: { code: 'CT' } })
  })
  it('nothing without a report, an ID, or for inactive staff', () => {
    expect(machineStaffLine(null, rama)).toBeNull()
    expect(machineStaffLine(idx([]), { attendance_user_id: '', is_active: true })).toBeNull()
    expect(machineStaffLine(idx([{ attendance_user_id: '210', error: 'x' }]), { ...rama, is_active: false })).toBeNull()
  })
})
