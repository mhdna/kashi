// What the till says about putting a branch's staff on the attendance
// machine (each till reports `attendance_staff` with its settings). The Staff
// list shows it under each person, so a failed write is visible in kashi.

// machineStaffIndex keeps the newest report among the branch's tills, keyed
// by attendance ID. null when no till reports it (older tills, no machine).
export function machineStaffIndex (registers) {
  let newest = null
  for (const reg of registers || []) {
    const list = reg?.reported_settings?.attendance_staff
    if (!Array.isArray(list)) {continue}
    const at = reg.reported_settings_at ? Date.parse(reg.reported_settings_at) : 0
    if (!newest || at > newest.at) {newest = { at, code: reg.code, list }}
  }
  if (!newest) {return null}
  const byId = new Map()
  for (const row of newest.list) {
    const id = String(row?.attendance_user_id ?? '').trim()
    if (id) {byId.set(id, row)}
  }
  return { code: newest.code, byId }
}

// machineStaffLine is the line under one person, or null for none.
// tone: 'muted' or 'error'; key and params go through t().
export function machineStaffLine (index, person) {
  const id = String(person?.attendance_user_id ?? '').trim()
  if (!index || !id || !person.is_active) {return null}
  const row = index.byId.get(id)
  if (!row) {return { tone: 'muted', key: 'Waiting for the till {code}', params: { code: index.code } }}
  if (row.up_to_date) {return { tone: 'muted', key: 'On the attendance machine', params: {} }}
  if (row.error) {
    return {
      tone: 'error',
      key: row.on_machine ? 'Not updated on the attendance machine: {error}' : 'Not on the attendance machine: {error}',
      params: { error: row.error },
    }
  }
  return { tone: 'muted', key: 'Being written to the attendance machine', params: {} }
}

// machineSyncButton is the Staff dialog's "Sync from attendance machine"
// button for GET /branches/:id/machine_staff_sync. null hides it (no till has
// reported the machine's users). lit: there is something to do.
export function machineSyncButton (answer) {
  const plan = answer?.plan
  if (!plan || !plan.till) {return null}
  const add = plan.to_add?.length ?? 0
  const photos = (plan.photos?.length ?? 0) + (plan.photos_after_add ?? 0)
  const count = Number(answer.count ?? 0)
  if (count <= 0) {
    return { lit: false, count: 0, key: 'Everyone on the attendance machine is in kashi', params: {} }
  }
  if (add > 0 && photos > 0) {
    return { lit: true, count, key: '{add} to add (inactive), {photos} photos from the door', params: { add, photos } }
  }
  if (add > 0) {return { lit: true, count, key: '{add} to add (inactive)', params: { add } }}
  return { lit: true, count, key: '{photos} photos from the door', params: { photos } }
}
