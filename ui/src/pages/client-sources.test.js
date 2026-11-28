import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'
import fixture from '@/utils/testdata/client_source_report.json'

// The How They Found Us page against the API's real answer (written by
// api/client_source_report_test.go).
const calls = []
let report
const error = vi.fn()
vi.mock('@/composables/useApi', () => ({
  authFetch: async url => {
    const path = String(url).replace('http://test/api', '')
    calls.push(path)
    if (path.startsWith('/branches')) {return { ok: true, status: 200, json: async () => ({ branches: [{ id: 3, name: 'Centro' }, { id: 7, name: 'Hara' }] }) }}
    if (report === null) {return { ok: false, status: 500, json: async () => ({ error: 'boom' }) }}
    return { ok: true, status: 200, json: async () => report }
  },
}))
vi.mock('@/config', () => ({ API_BASE: 'http://test/api' }))
vi.mock('@/composables/useNotify', () => ({ useNotify: () => ({ success: vi.fn(), error }) }))
vi.mock('@/composables/usePageAccess', () => ({ usePageAccess: () => ({ canEdit: { value: true } }) }))

let wrapper = null
beforeEach(() => {
  calls.length = 0
  error.mockClear()
  report = fixture
})
afterEach(() => { wrapper?.unmount(); wrapper = null })

async function open () {
  const { default: Page } = await import('./client-sources.vue')
  wrapper = mount(Page, {
    global: { plugins: [vuetify()], stubs: { DateRangePicker: true, ClientSourcesDialog: true } },
  })
  await flushPromises()
  return wrapper
}

describe('How They Found Us page', () => {
  it('ranks the answers, most popular first, with counts and shares', async () => {
    const w = await open()
    const bars = w.findAll('[data-test="source-bar"]').map(b => b.text())
    expect(bars).toEqual([
      'Walking by13 customers, 45%',
      'A friend or family9 customers, 31%',
      'Social media7 customers, 24%',
    ])
    expect(w.find('[data-test="summary"]').text()).toBe('29 of 49 new customers answered')
  })

  it('breaks the answers down by branch', async () => {
    const w = await open()
    const lines = w.findAll('[data-test="by-branch"] tbody tr')
      .map(tr => tr.findAll('td').map(td => td.text()))
    expect(lines).toEqual([
      ['Centro', '12', '0', '5', '17'],
      ['Hara', '0', '9', '2', '11'],
      ['No branch', '1', '0', '0', '1'],
    ])
  })

  it('asks again for the picked dates and branches', async () => {
    const w = await open()
    w.findComponent({ name: 'VSelect' }).vm.$emit('update:modelValue', [3, 7])
    await flushPromises()
    w.findComponent({ name: 'DateRangePicker' }).vm.$emit('update:modelValue', ['2026-11-01', '2026-11-28'])
    await flushPromises()
    expect(calls.at(-1)).toBe('/client_source_report?from=2026-11-01&to=2026-11-28&branch_ids=3&branch_ids=7')
  })

  it('says so when nobody answered', async () => {
    report = { sources: fixture.sources, rows: [{ source_id: 0, branch_id: 3, client_count: 4 }] }
    const w = await open()
    expect(w.find('[data-test="empty"]').exists()).toBe(true)
    expect(w.find('[data-test="by-branch"]').exists()).toBe(false)
  })

  it('shows the error when the report fails', async () => {
    report = null
    await open()
    expect(error).toHaveBeenCalledWith('boom')
  })
})
