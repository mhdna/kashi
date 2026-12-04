import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { setLocale } from '@/i18n'
import { vuetify } from '@/test/vuetify'
// What kashi's API really sends (TestOnAccountReportPeriod).
import api from '@/utils/testdata/on_account_report.json'

globalThis.visualViewport ??= { width: 1024, height: 768, offsetTop: 0, offsetLeft: 0, scale: 1, addEventListener () {}, removeEventListener () {} }

const requests = []
let answer = async () => api
vi.mock('@/composables/useApi', () => ({
  authFetch: async (url) => {
    requests.push(url)
    const data = await answer(url)
    return { ok: true, status: 200, json: async () => data }
  },
}))
vi.mock('@/config', () => ({ API_BASE: 'http://test/api' }))
vi.mock('@/composables/useBranches', () => ({
  useBranches: () => ({ branches: ref([{ id: 2, name: 'Hara' }]), fetchBranches: async () => {} }),
}))
const printReport = vi.fn(async () => {})
vi.mock('@/utils/reportExport', () => ({ printReport: (...args) => printReport(...args) }))
vi.mock('@/composables/useNotify', () => ({ useNotify: () => ({ error: vi.fn(), success: vi.fn() }) }))

const store = new Map()
globalThis.localStorage = {
  getItem: k => (store.has(k) ? store.get(k) : null),
  setItem: (k, v) => store.set(k, String(v)),
  removeItem: k => store.delete(k),
  clear: () => store.clear(),
}

let wrapper = null
beforeEach(() => {
  setActivePinia(createPinia())
  setLocale?.('en')
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date(2026, 11, 4, 15, 0))
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  document.body.innerHTML = ''
  printReport.mockClear()
  requests.length = 0
  store.clear()
  answer = async () => api
  vi.useRealTimers()
})

async function open () {
  const { default: Page } = await import('./on-account.vue')
  wrapper = mount(Page, { global: { plugins: [vuetify()] }, attachTo: document.body })
  await flushPromises()
  await flushPromises()
  return wrapper
}
const find = sel => wrapper.find(`[data-test="${sel}"]`)
const query = url => new URL(url).searchParams

describe('On Account page', () => {
  it('the reported case: opens on the 26th of last month to yesterday, with everyone and a total', async () => {
    await open()
    const q = query(requests.at(-1))
    expect(new URL(requests.at(-1)).pathname).toBe('/api/on_account_report')
    expect(q.get('from')).toBe('2026-11-26')
    expect(q.get('to')).toBe('2026-12-03')
    expect(q.has('branch_id')).toBe(false)
    expect(find('total').text()).toBe('$130.00')
    expect(find('counts').text()).toContain('3')
    expect(find('person-c6').text()).toContain('Maya Haddad')
    expect(find('person-c6').text()).toContain('$85.00')
    expect(find('person-none').text()).toContain('No client')
    expect(find('excluded').exists()).toBe(false)
  })

  it('unticking a person leaves them out of the total, and ticking brings them back', async () => {
    await open()
    await find('include-c6').find('input').setValue(false)
    expect(find('total').text()).toBe('$45.00')
    expect(find('excluded').text()).toContain('$85.00')
    expect(JSON.parse(store.get('kashi.onAccount')).excluded).toEqual(['c6'])
    await find('include-c6').find('input').setValue(true)
    expect(find('total').text()).toBe('$130.00')
    expect(find('excluded').exists()).toBe(false)
  })

  it('remembers who was left out on the next visit', async () => {
    store.set('kashi.onAccount', JSON.stringify({ preset: 'cycle', excluded: ['c7', 'none'] }))
    await open()
    expect(find('total').text()).toBe('$85.00')
    expect(find('include-c7').find('input').element.checked).toBe(false)
  })

  it('leave all out then include all, limited to who the search shows', async () => {
    await open()
    await find('exclude-all').trigger('click')
    expect(find('total').text()).toBe('$0.00')
    await find('search').find('input').setValue('omar')
    expect(find('person-c6').exists()).toBe(false)
    await find('include-all').trigger('click')
    expect(find('total').text()).toBe('$30.00')
  })

  it('opening a person shows each of their sales', async () => {
    await open()
    expect(find('sales-c6').exists()).toBe(false)
    await find('open-c6').trigger('click')
    const rows = find('sales-c6').findAll('tbody tr')
    expect(rows).toHaveLength(2)
    expect(rows[0].text()).toContain('SA/HR/2026/01')
    expect(rows[0].text()).toContain('$60.00')
  })

  it('a quick pick asks for its days, and all time sends none', async () => {
    await open()
    await find('preset-last-month').trigger('click')
    await flushPromises()
    expect(query(requests.at(-1)).get('from')).toBe('2026-11-01')
    expect(query(requests.at(-1)).get('to')).toBe('2026-11-30')
    await find('preset-all').trigger('click')
    await flushPromises()
    expect(query(requests.at(-1)).has('from')).toBe(false)
    expect(query(requests.at(-1)).has('to')).toBe(false)
  })

  it('nobody owes anything: says so', async () => {
    answer = async () => ({ sales: [], total: 0 })
    await open()
    expect(find('empty').exists()).toBe(true)
    expect(find('total').text()).toBe('$0.00')
  })

  it('only the latest answer fills the page', async () => {
    let release
    answer = async (url) => (query(url).get('from') === '2026-11-26' ? new Promise(r => { release = () => r(api) }) : { sales: [], total: 0 })
    const { default: Page } = await import('./on-account.vue')
    wrapper = mount(Page, { global: { plugins: [vuetify()] }, attachTo: document.body })
    await flushPromises()
    await find('preset-yesterday').trigger('click')
    await flushPromises()
    release()
    await flushPromises()
    expect(find('empty').exists()).toBe(true)
  })

  it('Export PDF prints the people kept and their total', async () => {
    await open()
    await find('include-c7').find('input').setValue(false)
    await find('export-pdf').trigger('click')
    await flushPromises()
    expect(printReport).toHaveBeenCalledTimes(1)
    const sheet = printReport.mock.calls[0][0]
    expect(sheet.textContent).toContain('Maya Haddad')
    expect(sheet.textContent).not.toContain('Omar Khoury')
    expect(sheet.textContent).toContain('$100.00')
  })

  it('nothing in long dashes or dots', async () => {
    await open()
    await find('open-c6').trigger('click')
    for (const bad of ['—', '–', '·', '•']) {
      expect(wrapper.text()).not.toContain(bad)
    }
  })
})
