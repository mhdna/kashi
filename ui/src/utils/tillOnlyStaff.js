// A till's own staff records (no kashi id), as each till reports them in its
// settings report (kashi-pos salesperson_merge_command.go, till_only_staff),
// for the Staff dialog's merge list.

// One row per till-only record of every till of the branch, by name.
export function tillOnlyStaffRows (registers) {
  const rows = []
  for (const reg of registers || []) {
    const staff = reg?.reported_settings?.till_only_staff
    if (!Array.isArray(staff)) {continue}
    for (const s of staff) {
      const id = Number(s?.id)
      if (!Number.isInteger(id) || id <= 0) {continue}
      rows.push({
        key: `${reg.id}:${id}`,
        registerId: reg.id,
        till: reg.name || reg.code || String(reg.id),
        localId: id,
        name: String(s.name || '').trim(),
        sales: Number(s.sales) || 0,
      })
    }
  }
  return rows.toSorted((a, b) => a.name.localeCompare(b.name) || a.till.localeCompare(b.till))
}

const words = name => String(name || '').toLowerCase().split(/\s+/).filter(Boolean)

// The kashi salesperson a till-only name most likely is, or null: the only
// one with the same name ignoring case and doubled letters ("Elena Aboud" is
// "Elena Abboud"), else the only one sharing its first name. A guess for the
// admin to check, never merged without them.
export function likelyMatch (name, people) {
  const squash = s => words(s).join(' ').replace(/(.)\1+/g, '$1')
  const same = people.filter(p => squash(p.name) === squash(name))
  if (same.length === 1) {return same[0]}
  const first = words(name)[0]
  if (!first) {return null}
  const byFirst = people.filter(p => words(p.name)[0] === first)
  return byFirst.length === 1 ? byFirst[0] : null
}
