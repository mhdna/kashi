import { ymd } from '@/utils/dates'

// On Account page logic (api/on_account_report.go sends one row per sale
// with what is still owed on it). People are grouped by client; a sale with
// no client is its own "no client" group.

export const NO_CLIENT = 'none'

export function personKey (sale) {
  return sale.client_id ? `c${sale.client_id}` : NO_CLIENT
}

// One entry per person, biggest balance first, each with its sales oldest first.
export function groupByPerson (sales = []) {
  const byKey = new Map()
  for (const sale of sales) {
    const key = personKey(sale)
    let person = byKey.get(key)
    if (!person) {
      person = { key, clientId: sale.client_id || 0, name: sale.client_name || '', phone: sale.client_phone || '', sales: [], total: 0 }
      byKey.set(key, person)
    }
    person.sales.push(sale)
    person.total += sale.on_account
  }
  const people = [...byKey.values()]
  for (const p of people) {
    p.sales.sort((a, b) => String(a.occurred_at).localeCompare(String(b.occurred_at)) || a.id - b.id)
  }
  return people.toSorted((a, b) => b.total - a.total || a.name.localeCompare(b.name))
}

// Totals of the people left in (excluded is a Set of keys).
export function summarize (people, excluded = new Set()) {
  const out = { total: 0, sales: 0, people: 0, excludedTotal: 0, excludedPeople: 0 }
  for (const p of people) {
    if (excluded.has(p.key)) {
      out.excludedTotal += p.total
      out.excludedPeople++
    } else {
      out.total += p.total
      out.sales += p.sales.length
      out.people++
    }
  }
  return out
}

// Search by name or phone; the phone matches whatever its spacing or +.
export function matchesSearch (person, search) {
  const q = String(search || '').trim().toLowerCase()
  if (!q) {return true}
  if (person.name.toLowerCase().includes(q)) {return true}
  const digits = q.replace(/\D/g, '')
  return digits.length > 0 && !/\p{L}/u.test(q) && person.phone.replace(/\D/g, '').includes(digits)
}

// Inclusive Beirut days for the quick picks, from today's date.
export function presetRange (preset, today = new Date()) {
  const d = (y, m, day) => ymd(new Date(y, m, day))
  const y = today.getFullYear()
  const m = today.getMonth()
  const day = today.getDate()
  switch (preset) {
    case 'cycle': { return { from: d(y, m - 1, 26), to: d(y, m, day - 1) }
    }
    case 'yesterday': { return { from: d(y, m, day - 1), to: d(y, m, day - 1) }
    }
    case 'week': { return { from: d(y, m, day - 7), to: d(y, m, day - 1) }
    }
    case 'month': { return { from: d(y, m, 1), to: d(y, m, day) }
    }
    case 'last-month': { return { from: d(y, m - 1, 1), to: d(y, m, 0) }
    }
    case 'all': { return { from: '', to: '' }
    }
    default: { return null
    }
  }
}

// The PDF's tables: one line per person left in, then each one's sales.
export function reportTables (people, excluded, { money, date, noClient, t = s => s }) {
  const kept = people.filter(p => !excluded.has(p.key))
  const sum = summarize(people, excluded)
  const name = p => p.name || noClient
  const tables = [{
    title: t('Clients'),
    columns: [{ title: t('Name') }, { title: t('Phone') }, { title: t('Sales'), num: true }, { title: t('Owed'), num: true }],
    rows: kept.map(p => [name(p), p.phone, String(p.sales.length), money(p.total)]),
    total: [t('Total'), '', String(sum.sales), money(sum.total)],
    empty: t('Nobody owes anything in this period.'),
  }]
  for (const p of kept) {
    tables.push({
      title: `${name(p)}: ${money(p.total)}`,
      columns: [{ title: t('Date') }, { title: t('Invoice') }, { title: t('Branch') }, { title: t('Salesperson') }, { title: t('Sale'), num: true }, { title: t('Owed'), num: true }],
      rows: p.sales.map(s => [date(s.occurred_at), s.branch_invoice_code, s.branch_name, s.salesperson_name, money(s.grand_total), money(s.on_account)]),
      empty: '',
    })
  }
  return tables
}
