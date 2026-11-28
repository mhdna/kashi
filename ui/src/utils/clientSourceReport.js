// The How They Found Us page. GET /client_source_report answers
// { sources, rows: [{ source_id, branch_id, client_count }] }, source_id 0
// meaning no answer and branch_id 0 no branch.
import { withShares } from './clientSources'

export function reportQuery (range, branchIds) {
  const query = new URLSearchParams()
  if (range?.length) {
    query.set('from', String(range[0]).slice(0, 10))
    query.set('to', String(range.at(-1)).slice(0, 10))
  }
  for (const id of branchIds || []) {query.append('branch_ids', id)}
  const text = query.toString()
  return text ? `?${text}` : ''
}

// The answers, most popular first, with whole percent shares of those who
// answered that add up to 100. A hidden option nobody gave is left out.
// width is the bar's length against the top answer, 0 to 100.
export function rankedSources (sources, rows) {
  const counts = new Map()
  for (const r of rows || []) {
    counts.set(r.source_id, (counts.get(r.source_id) || 0) + Number(r.client_count))
  }
  const list = withShares((sources || [])
    .map(s => ({ ...s, client_count: counts.get(s.id) || 0 }))
    .filter(s => s.is_active || s.client_count > 0))
    .toSorted((a, b) => b.client_count - a.client_count)
  const top = list[0]?.client_count || 0
  return list.map(s => ({ ...s, width: top ? (s.client_count * 100) / top : 0 }))
}

export function reportTotals (rows) {
  let added = 0
  let answered = 0
  for (const r of rows || []) {
    added += Number(r.client_count)
    if (r.source_id !== 0) {answered += Number(r.client_count)}
  }
  return { added, answered }
}

// One line per branch that got an answer, busiest first: its count for each
// ranked answer (in that order), its total and its own top answer.
export function branchBreakdown (ranked, rows) {
  const byBranch = new Map()
  for (const r of rows || []) {
    if (r.source_id === 0) {continue}
    if (!byBranch.has(r.branch_id)) {byBranch.set(r.branch_id, new Map())}
    const counts = byBranch.get(r.branch_id)
    counts.set(r.source_id, (counts.get(r.source_id) || 0) + Number(r.client_count))
  }
  return [...byBranch]
    .map(([branchId, counts]) => {
      const values = ranked.map(s => counts.get(s.id) || 0)
      return { branchId, values, total: values.reduce((a, b) => a + b, 0), top: Math.max(0, ...values) }
    })
    .toSorted((a, b) => (b.total - a.total) || (a.branchId - b.branchId))
}
