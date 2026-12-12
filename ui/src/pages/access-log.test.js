import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'
import fixture from '@/utils/testdata/access_log.json'

// The Access log page against kashi's real answer (written by
// api/attendance_access_log_test.go).
process.env.TZ = 'Asia/Beirut'

const calls = []
let answer
let pictureFails = false
vi.mock('@/composables/useApi', () => ({
  authFetch: async url => {
    const path = String(url).replace('http://test/api', '')
    calls.push(path)
    if (path.startsWith('/branches')) {return { ok: true, status: 200, json: async () => ({ branches: [{ id: 3, name: 'Centro' }, { id: 7, name: 'Hara' }] }) }}
    if (path.includes('/picture')) {
      if (pictureFails) {return { ok: false, status: 404, json: async () => ({}) }}
      return { ok: true, status: 200, blob: async () => new Blob(['jpg']) }
    }
    if (answer === null) {return { ok: false, status: 500, json: async () => ({ error: 'boom' }) }}
    return { ok: true, status: 200, json: async () => answer }
  },
}))
vi.mock('@/config', () => ({ API_BASE: 'http://test/api' }))

let wrapper = null
beforeEach(() => {
  calls.length = 0
  answer = fixture
  pictureFails = false
  globalThis.URL.createObjectURL = vi.fn(() => 'blob:picture')
  globalThis.URL.revokeObjectURL = vi.fn()
})
afterEach(() => { wrapper?.unmount(); wrapper = null })

async function open () {
  const { default: Page } = await import('./access-log.vue')
  wrapper = mount(Page, {
    global: { plugins: [vuetify()], stubs: { VDialog: { props: ['modelValue'], template: '<div v-if="modelValue"><slot /></div>' } } },
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

const cells = (w, name) => w.findAll(`[data-test="${name}"]`).map(c => c.text())

describe('Access log page', () => {
  it('opens on the first branch, today, every entry newest first', async () => {
    const w = await open()
    const list = calls.find(c => c.startsWith('/access_log?'))
    expect(list).toMatch(/^\/access_log\?branch_id=3&day=\d{4}-\d{2}-\d{2}$/)
    expect(cells(w, 'time')).toEqual(['19:00:38', '18:02:38', '18:01:38', '18:00:38'])
    expect(cells(w, 'who')).toEqual(['Mahdi Abbas', 'Not in kashiMachine ID 77, nobody in kashi has it', 'Visitor', 'Mahdi Abbas'])
    expect(cells(w, 'how')).toEqual(['Face, door A', 'Face, door A', 'Face', 'Face, door A'])
    expect(cells(w, 'result')).toEqual(['Let in', 'Let in', 'Refused', 'Let in'])
    expect(w.findAll('[data-test="result"]')[2].classes()).toContain('text-error')
  })

  it('shows the visitor\'s picture and opens it full size; the others say it is coming', async () => {
    const w = await open()
    const thumbs = w.findAll('[data-test="thumb"]')
    expect(thumbs).toHaveLength(1)
    expect(calls.filter(c => c.includes('/picture'))).toEqual(['/access_log/3/picture'])
    expect(thumbs[0].find('img').attributes('src')).toBe('blob:picture')
    expect(w.findAll('[data-test="row"]')[0].text()).toContain('Coming')
    await thumbs[0].trigger('click')
    await flushPromises()
    expect(w.find('[data-test="full-picture"]').attributes('src')).toBe('blob:picture')
  })

  it('filters with counts that add up', async () => {
    const w = await open()
    const label = f => w.find(`[data-test="filter-${f}"]`).text()
    expect([label('all'), label('staff'), label('visitors'), label('refused')]).toEqual(['All 4', 'Staff 3', 'Visitors 1', 'Refused 1'])
    await w.find('[data-test="filter-visitors"]').trigger('click')
    expect(cells(w, 'who')).toEqual(['Visitor'])
    await w.find('[data-test="filter-refused"]').trigger('click')
    expect(cells(w, 'result')).toEqual(['Refused'])
    await w.find('[data-test="filter-staff"]').trigger('click')
    expect(cells(w, 'who')).toHaveLength(3)
  })

  it('steps back a day and reloads; next day stops at today', async () => {
    const w = await open()
    expect(w.find('[data-test="next-day"]').attributes('disabled')).toBeDefined()
    const before = calls.filter(c => c.startsWith('/access_log?')).length
    await w.find('[data-test="prev-day"]').trigger('click')
    await flushPromises()
    const lists = calls.filter(c => c.startsWith('/access_log?'))
    expect(lists).toHaveLength(before + 1)
    const [first, second] = [lists.at(-2), lists.at(-1)].map(c => new Date(c.split('day=')[1]))
    expect((first - second) / 86_400_000).toBe(1)
    expect(w.find('[data-test="next-day"]').attributes('disabled')).toBeUndefined()
  })

  it('an empty day says how entries get here', async () => {
    answer = { entries: [] }
    const w = await open()
    expect(w.find('[data-test="empty"]').text()).toContain('Nothing at the door on this day.')
    expect(w.find('[data-test="empty"]').text()).toContain('every 15 minutes')
    expect(w.find('[data-test="empty"]').text()).not.toContain('panel password')
  })

  it('a filter with nothing in it says so', async () => {
    answer = { entries: fixture.entries.filter(e => e.device_user_id !== '') }
    const w = await open()
    await w.find('[data-test="filter-refused"]').trigger('click')
    expect(w.find('[data-test="empty"]').text()).toBe('No entries match this filter.')
  })

  it('a failed load shows the error', async () => {
    answer = null
    const w = await open()
    expect(w.find('[data-test="error"]').text()).toContain('boom')
  })

  it('a picture that fails to load leaves an empty frame', async () => {
    pictureFails = true
    const w = await open()
    expect(w.findAll('[data-test="thumb"]')).toHaveLength(1)
    expect(w.find('[data-test="thumb"] img').exists()).toBe(false)
  })

  it('says what each till last reported, from the real answer', async () => {
    const w = await open()
    expect(w.find('[data-test="till-status-ok"]').text()).toBe('CT read the machine at 10/12 18:05.')
    expect(w.find('[data-test="till-status-error"]').exists()).toBe(false)
  })

  it('an empty day shows why the till sends nothing', async () => {
    answer = { entries: [], tills: [{ code: 'CT', reported_at: '2026-12-11T08:00:00Z', status: { enabled: true, panel_password_set: true, read_error: 'the attendance machine refused the panel password', send_error: '', waiting: 0, last_read_at: '' } }] }
    const w = await open()
    expect(w.find('[data-test="till-status-error"]').text()).toBe('CT could not read the machine: the attendance machine refused the panel password')
    expect(w.find('[data-test="till-status-error"]').classes()).toContain('text-error')
    expect(w.find('[data-test="empty"]').exists()).toBe(true)
  })

  it('an old answer without tills shows no status', async () => {
    answer = { entries: fixture.entries }
    const w = await open()
    expect(w.find('[data-test="till-statuses"]').exists()).toBe(false)
    expect(w.findAll('[data-test="row"]').length).toBe(4)
  })

  it('lays entries out as picture cards, refused ones outlined, no table', async () => {
    const w = await open()
    expect(w.find('table').exists()).toBe(false)
    const cards = w.findAll('[data-test="grid"] [data-test="row"]')
    expect(cards).toHaveLength(4)
    expect(cards.map(c => c.classes().includes('access-card--refused'))).toEqual([false, false, true, false])
    expect(cards[2].find('[data-test="thumb"] img').attributes('src')).toBe('blob:picture')
    expect(cards[0].find('[data-test="thumb"]').exists()).toBe(false)
    expect(cards[0].text()).toContain('Coming')
  })
})
