import { describe, expect, it } from 'vitest'
import { machineStaffIndex, machineStaffLine, machineSyncButton } from './machineStaff'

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

describe('machineSyncButton', () => {
  const plan = (toAdd, photos, after = 0) => ({ till: 'CT', to_add: Array.from({ length: toAdd }, (_, i) => ({ user_id: String(i) })), photos: Array.from({ length: photos }, (_, i) => ({ salesperson_id: i })), photos_after_add: after })
  it('is hidden until a till reports the machine', () => {
    expect(machineSyncButton(null)).toBeNull()
    expect(machineSyncButton({ plan: { till: '', to_add: [], photos: [] }, count: 0 })).toBeNull()
  })
  it('is dark when there is nothing to do', () => {
    expect(machineSyncButton({ plan: plan(0, 0), count: 0 })).toEqual({ lit: false, count: 0, key: 'Everyone on the attendance machine is in kashi', params: {} })
  })
  it('lights with what it will do (Centro: 34 people, some with door pictures)', () => {
    expect(machineSyncButton({ plan: plan(34, 1, 5), count: 35 })).toEqual({ lit: true, count: 35, key: '{add} to add (inactive), {photos} photos from the door', params: { add: 34, photos: 6 } })
    expect(machineSyncButton({ plan: plan(2, 0), count: 2 }).key).toBe('{add} to add (inactive)')
    expect(machineSyncButton({ plan: plan(0, 3), count: 3 })).toEqual({ lit: true, count: 3, key: '{photos} photos from the door', params: { photos: 3 } })
  })
})
