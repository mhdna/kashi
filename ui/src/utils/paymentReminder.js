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
    lock_seconds: 5,
    print_delay_seconds: 0,
    // YYYY-MM-DD: the card counts down "This till stops working in N days".
    stop_date: '',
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
  return form
}

function clamp (n, lo, hi, fallback) {
  const v = Math.floor(Number(n))
  return Number.isFinite(v) ? Math.min(hi, Math.max(lo, v)) : fallback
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
    lock_seconds: clamp(form.lock_seconds, 1, 60, 5),
    print_delay_seconds: clamp(form.print_delay_seconds, 0, 30, 0),
    stop_date: /^\d{4}-\d{2}-\d{2}$/.test(form.stop_date || '') ? form.stop_date : '',
  })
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
