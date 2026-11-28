import { describe, expect, it } from 'vitest'
import { branchBreakdown, rankedSources, reportQuery, reportTotals } from './clientSourceReport'
import fixture from './testdata/client_source_report.json'

const sum = list => list.reduce((a, b) => a + b, 0)

describe('client source report', () => {
  it('builds the query', () => {
    expect(reportQuery([], [])).toBe('')
    expect(reportQuery(['2026-11-01T00:00:00', '2026-11-02T00:00:00'], [])).toBe('?from=2026-11-01&to=2026-11-02')
    expect(reportQuery([], [3])).toBe('?branch_ids=3')
  })

  it('leaves out a hidden option nobody gave, keeps one somebody did', () => {
    const names = rankedSources(fixture.sources, fixture.rows).map(r => r.name)
    expect(names).not.toContain('Radio')
    expect(rankedSources(fixture.sources, [{ source_id: 6, branch_id: 3, client_count: 1 }])[0].name).toBe('Radio')
  })

  it('handles no data', () => {
    expect(reportTotals([])).toEqual({ added: 0, answered: 0 })
    expect(rankedSources([], [])).toEqual([])
    expect(branchBreakdown([], [])).toEqual([])
  })

  it('adds up for any mix', () => {
    let seed = 5
    const next = n => (seed = (seed * 16_807) % 2_147_483_647) % n
    for (let run = 0; run < 500; run++) {
      const rows = Array.from({ length: next(20) }, () => ({
        source_id: [0, 1, 3, 4, 6][next(5)], branch_id: [0, 3, 7][next(3)], client_count: next(1000) + 1,
      }))
      const totals = reportTotals(rows)
      const ranked = rankedSources(fixture.sources, rows)
      const lines = branchBreakdown(ranked, rows)
      expect(sum(ranked.map(r => r.client_count))).toBe(totals.answered)
      expect(sum(ranked.map(r => r.share))).toBe(totals.answered ? 100 : 0)
      expect(sum(lines.map(l => l.total))).toBe(totals.answered)
      for (const [i, source] of ranked.entries()) {
        expect(sum(lines.map(l => l.values[i]))).toBe(source.client_count)
        if (i > 0) {expect(source.client_count).toBeLessThanOrEqual(ranked[i - 1].client_count)}
        expect(source.width).toBeLessThanOrEqual(100)
      }
    }
  })
})
