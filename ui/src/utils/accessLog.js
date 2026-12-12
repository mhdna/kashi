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
    // The machine's day, YYYY-MM-DD.
    day: String(entry.day ?? '').slice(0, 10),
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

// "11/12 18:05" in the browser's time zone, or '' for no time.
function dayClock (iso) {
  if (!iso) {return ''}
  const at = new Date(iso)
  if (Number.isNaN(at.getTime())) {return ''}
  const pad = n => String(n).padStart(2, '0')
  return `${pad(at.getDate())}/${pad(at.getMonth() + 1)} ${pad(at.getHours())}:${pad(at.getMinutes())}`
}

// tillStatus is the line the page shows for one till: what it last said about
// reading the machine (its settings report's access_log_status, kashi-pos
// attendance_access_log.go). key is an English text the page translates with
// params; tone is 'error' when the till needs fixing.
export function tillStatus (till) {
  const code = till?.code ?? ''
  const s = till?.status
  if (!s || typeof s !== 'object') {
    if (!till?.reported_at) {return { code, tone: 'muted', key: '{code} has not reported to kashi yet.', params: { code } }}
    return { code, tone: 'error', key: '{code} runs a version that does not read the access log. Update it.', params: { code } }
  }
  if (!s.enabled) {return { code, tone: 'muted', key: 'Attendance is off on {code}, or it has no machine address.', params: { code } }}
  if (!s.panel_password_set) {
    return { code, tone: 'error', key: '{code} has no panel password. Set it in Branch settings, Attendance, Secrets.', params: { code } }
  }
  if (s.read_error) {return { code, tone: 'error', key: '{code} could not read the machine: {error}', params: { code, error: s.read_error } }}
  if (s.send_error) {
    return { code, tone: 'error', key: '{code} read the machine but could not send to kashi: {error}', params: { code, error: s.send_error } }
  }
  const at = dayClock(s.last_read_at)
  if (!at) {return { code, tone: 'muted', key: '{code} has not read the machine yet.', params: { code } }}
  if (s.waiting > 0) {
    return { code, tone: 'muted', key: '{code} read the machine at {at}; {n} entries are waiting to be sent.', params: { code, at, n: s.waiting } }
  }
  return { code, tone: 'ok', key: '{code} read the machine at {at}.', params: { code, at } }
}

// historyStatus is the line for a till still reading the machine's older
// history (kashi-pos readAccessHistory), or null: when it is done, or from a
// till too old to read the history (no history_done in its report).
export function historyStatus (till) {
  const s = till?.status
  if (!s || typeof s !== 'object' || s.history_done !== false || !s.enabled || !s.panel_password_set) {return null}
  const code = till.code ?? ''
  const day = s.history_oldest_day
  if (!day) {return { code, tone: 'muted', key: '{code} is starting to bring the older entries from the machine.', params: { code } }}
  const [y, m, d] = day.split('-')
  return { code, tone: 'muted', key: '{code} is still bringing older entries from the machine, back to {date} so far.', params: { code, date: `${d}/${m}/${y}` } }
}

// historyPending is true while any till is still bringing older entries,
// so the end of the feed isn't the end of the log yet.
export function historyPending (tills) {
  return Array.isArray(tills) && tills.some(till => historyStatus(till) !== null)
}

// tillStatuses for every till of the branch, in the order kashi sent them,
// each followed by its history line while it has one.
export function tillStatuses (tills) {
  if (!Array.isArray(tills)) {return []}
  return tills.flatMap(till => [tillStatus(till), historyStatus(till)].filter(Boolean))
}

// dayTitle names a day heading of the feed: Today, Yesterday, or the date.
export function dayTitle (day, now = new Date()) {
  if (!day) {return { key: 'Unknown day', params: {} }}
  const current = today(now)
  if (day === current) {return { key: 'Today', params: {} }}
  if (day === shiftDay(current, -1)) {return { key: 'Yesterday', params: {} }}
  const [y, m, d] = day.split('-')
  return { key: '{date}', params: { date: `${d}/${m}/${y}` } }
}

// groupByDay splits feed rows (already newest first) into one group per day,
// in order.
export function groupByDay (rows) {
  const groups = []
  for (const row of rows ?? []) {
    const last = groups.at(-1)
    if (last && last.day === row.day) {
      last.rows.push(row)
    } else {
      groups.push({ day: row.day, rows: [row] })
    }
  }
  return groups
}

// appendPage adds a newly loaded page to the feed, skipping any entry
// already shown (a till sending late never doubles a card).
export function appendPage (entries, page) {
  const seen = new Set(entries.map(e => e.id))
  return [...entries, ...(page ?? []).filter(e => !seen.has(e.id))]
}

// The day range picks of the page, in menu order. 'custom' uses the typed
// from/to days.
export const DAY_RANGES = ['all', 'today', 'yesterday', 'week', 'month', 'thisMonth', 'custom']

// dayRange is the { from, to } (YYYY-MM-DD, '' for open) a pick stands for.
export function dayRange (pick, now = new Date(), custom = {}) {
  const current = today(now)
  switch (pick) {
    case 'today': { return { from: current, to: current } }
    case 'yesterday': {
      const day = shiftDay(current, -1)
      return { from: day, to: day }
    }
    case 'week': { return { from: shiftDay(current, -6), to: current } }
    case 'month': { return { from: shiftDay(current, -29), to: current } }
    case 'thisMonth': { return { from: `${current.slice(0, 8)}01`, to: current } }
    case 'custom': {
      let from = custom.from || ''
      let to = custom.to || ''
      if (from && to && to < from) {[from, to] = [to, from]}
      return { from, to }
    }
    default: { return { from: '', to: '' } }
  }
}

// feedQuery is the GET /access_log query for one page of the feed.
export function feedQuery ({ branchId, filter = 'all', from = '', to = '', search = '', next = null, pageSize = 60 }) {
  const q = new URLSearchParams({ branch_id: String(branchId), filter, page_size: String(pageSize) })
  if (from) {q.set('from_day', from)}
  if (to) {q.set('to_day', to)}
  const term = search.trim()
  if (term) {q.set('q', term)}
  if (next) {
    q.set('before_day', next.day)
    q.set('before_entry', String(next.entry))
  }
  return q.toString()
}
