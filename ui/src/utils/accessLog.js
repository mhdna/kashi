// Rows and filters for the Access log page: every entry at a branch's
// attendance machine door (GET /access_log, api/attendance_access_log.go).
// Plain functions so the page logic is tested without mounting it.

export const ACCESS_FILTERS = ['all', 'staff', 'visitors', 'refused']

// The machine's access types (Akuvox "type"). Labels are English keys the
// page translates.
const METHODS = {
  0: 'Keypad code',
  1: 'QR code',
  2: 'PIN',
  3: 'Card',
  4: 'Face',
  5: 'Cloud',
  6: 'Remote',
  14: 'Body temperature',
  15: 'Card and PIN',
  16: 'Card and PIN',
  17: 'Motion',
  18: 'Face and PIN',
  19: 'Face and card',
}

export function methodLabel (method) {
  return METHODS[method] ?? null
}

// sqlc's nullable columns come as {Time, Valid} / {Int64, Valid}.
function nullable (value, field) {
  if (value && typeof value === 'object' && 'Valid' in value) {
    return value.Valid ? value[field] : null
  }
  return value ?? null
}

function clock (iso) {
  if (!iso) {return ''}
  const at = new Date(iso)
  if (Number.isNaN(at.getTime())) {return ''}
  return [at.getHours(), at.getMinutes(), at.getSeconds()].map(n => String(n).padStart(2, '0')).join(':')
}

// accessRow is what one table row shows.
export function accessRow (entry) {
  const salespersonId = nullable(entry.salesperson_id, 'Int64')
  const userId = entry.device_user_id ?? ''
  const known = userId !== ''
  return {
    id: entry.id,
    deviceEntryId: entry.device_entry_id,
    time: clock(nullable(entry.happened_at, 'Time')),
    // Kashi's current name for a linked person; the machine's spelling
    // otherwise (it may be cut short or older).
    name: salespersonId ? (entry.salesperson_name || entry.name) : (known ? entry.name : ''),
    machineName: entry.name ?? '',
    userId,
    staff: known,
    linked: Boolean(salespersonId),
    salespersonId,
    refused: entry.status !== 0,
    method: methodLabel(entry.method),
    methodCode: entry.method,
    door: entry.door ?? '',
    picture: Boolean(entry.picture_ready),
    // The till said a picture is coming but it hasn't arrived yet.
    pictureWaiting: Boolean(entry.has_picture) && !entry.picture_ready,
  }
}

export function matchesFilter (row, filter) {
  switch (filter) {
    case 'staff': { return row.staff }
    case 'visitors': { return !row.staff }
    case 'refused': { return row.refused }
    default: { return true }
  }
}

export function accessRows (entries, filter = 'all') {
  return (entries ?? []).map(entry => accessRow(entry)).filter(row => matchesFilter(row, filter))
}

export function accessCounts (entries) {
  const rows = accessRows(entries)
  return Object.fromEntries(ACCESS_FILTERS.map(f => [f, rows.filter(row => matchesFilter(row, f)).length]))
}

// shiftDay moves a YYYY-MM-DD day by n days (calendar days, no time zone).
export function shiftDay (day, n) {
  const [y, m, d] = day.split('-').map(Number)
  const at = new Date(Date.UTC(y, m - 1, d + n))
  return at.toISOString().slice(0, 10)
}

export function today (now = new Date()) {
  return [now.getFullYear(), now.getMonth() + 1, now.getDate()].map((n, i) => String(n).padStart(i === 0 ? 4 : 2, '0')).join('-')
}
