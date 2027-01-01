// A month that starts on a set day, like a pay month from the 25th to the
// 25th (pages/salesperson-performance.vue). The cycle that starts on the
// 25th of November runs up to and including the 24th of December, so no day
// is in two cycles. A start day past the end of a short month starts on that
// month's last day (31 in February is the 28th or 29th).

import { ymd } from './dates'

const clampDay = (year, month, day) => Math.min(day, new Date(year, month + 1, 0).getDate())
const startOf = (year, month, day) => new Date(year, month, clampDay(year, month, day))

// cycleBounds: the cycle containing `today` moved by `offset` cycles (-1 is
// the one before), as inclusive YYYY-MM-DD days.
export function cycleBounds (startDay, today = new Date(), offset = 0) {
  const day = Math.min(Math.max(Math.trunc(Number(startDay)) || 1, 1), 31)
  const year = today.getFullYear()
  let month = today.getMonth()
  if (today.getDate() < clampDay(year, month, day)) {month -= 1}
  month += Math.trunc(Number(offset)) || 0
  const from = startOf(year, month, day)
  const next = startOf(from.getFullYear(), from.getMonth() + 1, day)
  const to = new Date(next.getFullYear(), next.getMonth(), next.getDate() - 1)
  return { from: ymd(from), to: ymd(to) }
}

// cycleLabel: "25 Nov 2026 to 24 Dec 2026", in the browser's language.
export function cycleLabel ({ from, to }, words = (a, b) => `${a} to ${b}`) {
  const show = key => new Date(`${key}T00:00:00`).toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' })
  return words(show(from), show(to))
}
