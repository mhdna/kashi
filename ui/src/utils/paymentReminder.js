// The "please pay" card a branch's tills show after each checkout (kashi-pos
// payment_reminder.go). Stored in branch_settings.payment_reminder as JSON;
// '' is off.

// The till refuses a logo over this; checked here first so the admin hears it.
export const MAX_LOGO_BYTES = 300_000

export function emptyReminder () {
  return {
    enabled: false,
    logo: '',
    badge: 'CANCELLATION WARNING',
    title: '',
    subtitle: '',
    message: '',
    lock_seconds: 10,
    print_delay_seconds: 0,
    // YYYY-MM-DD: the card counts down "This till stops working in N days".
    stop_date: '',
    // YYYY-MM-DD: the till counts the months due from it, one more on every
    // 13th, in place of the subtitle.
    unpaid_since: '',
    // In dollars on the form, sent as amount_due_cents; 0 for none. The till
    // shows "41.48$ (2 months due)" in place of the second line.
    amount_due: 0,
  }
}

// The form for a stored value; anything unreadable is a fresh, off card.
export function parseReminder (raw) {
  const form = emptyReminder()
  if (typeof raw !== 'string' || raw.trim() === '') {return form}
  let stored
  try {
    stored = JSON.parse(raw)
  } catch {
    return form
  }
  if (!stored || typeof stored !== 'object') {return form}
  for (const key of Object.keys(form)) {
    if (typeof stored[key] === typeof form[key]) {form[key] = stored[key]}
  }
  form.amount_due = amountCents(stored.amount_due_cents) / 100
  return form
}

function clamp (n, lo, hi, fallback) {
  const v = Math.floor(Number(n))
  return Number.isFinite(v) ? Math.min(hi, Math.max(lo, v)) : fallback
}

// A whole, positive number of cents, else 0.
function amountCents (v) {
  const n = Math.round(Number(v))
  return Number.isFinite(n) && n > 0 ? n : 0
}

// The amount as the till shows it: "41.48$".
export function formatAmountDue (cents) {
  return `${(cents / 100).toFixed(2)}$`
}

// The value to send: '' when off, so a branch that paid has nothing left.
export function reminderJSON (form) {
  if (!form?.enabled) {return ''}
  return JSON.stringify({
    enabled: true,
    logo: form.logo || '',
    badge: (form.badge || '').trim(),
    title: (form.title || '').trim(),
    subtitle: (form.subtitle || '').trim(),
    message: (form.message || '').trim(),
    lock_seconds: clamp(form.lock_seconds, 10, 60, 10),
    print_delay_seconds: clamp(form.print_delay_seconds, 0, 30, 0),
    stop_date: /^\d{4}-\d{2}-\d{2}$/.test(form.stop_date || '') ? form.stop_date : '',
    unpaid_since: /^\d{4}-\d{2}-\d{2}$/.test(form.unpaid_since || '') ? form.unpaid_since : '',
    amount_due_cents: amountCents(Number(form.amount_due) * 100),
  })
}

// How long it has been unpaid as of now, the way the till counts it (kashi-pos
// lib/paymentReminder.ts unpaidFor): whole calendar months since the date (a
// month after 31/01 is the end of February), then the days left over. Null
// without a readable date or before it.
export function unpaidFor (since, now) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(since || '')
  if (!m) {return null}
  const [y, mo, d] = [Number(m[1]), Number(m[2]) - 1, Number(m[3])]
  if (mo > 11 || d < 1 || d > 31) {return null}
  const day = (yy, mm, dd) => Date.UTC(yy, mm, dd) / 86_400_000
  const after = months => {
    const last = new Date(Date.UTC(y, mo + months + 1, 0)).getUTCDate()
    return day(y, mo + months, Math.min(d, last))
  }
  const today = day(now.getFullYear(), now.getMonth(), now.getDate())
  if (today < day(y, mo, d)) {return null}
  let months = 0
  while (after(months + 1) <= today) {months++}
  return { months, days: Math.round(today - after(months)) }
}

// Each month's bill falls due on this day of the month (kashi-pos billDueDay).
export const BILL_DUE_DAY = 13

// The monthly bills due, the way the till counts them (kashi-pos monthsDue):
// one for every 13th from the unpaid-since day through today, at least one
// once that day has come. From 02/11: 1 until 12/12, 2 from 13/12.
export function monthsDue (since, now) {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(since || '')
  if (!m || !unpaidFor(since, now)) {return 0}
  const [y, mo, d] = [Number(m[1]), Number(m[2]) - 1, Number(m[3])]
  const monthsApart = (now.getFullYear() - y) * 12 + (now.getMonth() - mo)
  const count = monthsApart + 1 - (d > BILL_DUE_DAY ? 1 : 0) - (now.getDate() < BILL_DUE_DAY ? 1 : 0)
  return Math.max(1, count)
}

// The card's second line as the till's checkout card shows it today (kashi-pos
// reminderSubtitle): the months due ("2 months due"), or the subtitle without
// a date. The amount is never on the card: only the till's sync dialog shows
// it ("41.48$ (2 months due)", syncRowLine).
export function unpaidLine (form, now, t = (s, p) => s.replace(/\{(\w+)\}/g, (_, k) => p[k])) {
  const months = monthsDue(form?.unpaid_since, now)
  if (!months) {return form?.subtitle || ''}
  return months === 1 ? t('1 month due') : t('{n} months due', { n: months })
}

// The till's sync dialog hosting row: the line led by the amount when set.
export function syncRowLine (form, now, t = (s, p) => s.replace(/\{(\w+)\}/g, (_, k) => p[k])) {
  const cents = amountCents(Number(form?.amount_due) * 100)
  if (cents <= 0) {return unpaidLine(form, now, t)}
  const amount = formatAmountDue(cents)
  const months = monthsDue(form?.unpaid_since, now)
  if (!months) {return t('{amount} due', { amount })}
  return `${amount} (${months === 1 ? t('1 month due') : t('{n} months due', { n: months })})`
}

// Reads a picked image file as a data: URL; refuses non-images and big files.
export function readLogo (file) {
  return new Promise((resolve, reject) => {
    if (!file || !String(file.type).startsWith('image/')) {
      reject(new Error('Pick an image file'))
      return
    }
    // base64 grows the file by a third.
    if (Math.ceil(file.size / 3) * 4 > MAX_LOGO_BYTES) {
      reject(new Error('The logo is too big, use a picture under 220 KB'))
      return
    }
    const reader = new FileReader()
    reader.addEventListener('load', () => resolve(String(reader.result)))
    reader.addEventListener('error', () => reject(new Error('Could not read the picture')))
    reader.readAsDataURL(file)
  })
}
