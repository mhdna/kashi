import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'
import pages from '@/utils/testdata/access_log_pages.json'

// The Access log page against kashi's real answers: two pages of the feed
// (written by api/attendance_access_log_page_test.go TestAccessLogFeedFixture).
process.env.TZ = 'Asia/Beirut'

const calls = []
let answers
let failList = false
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
    if (failList) {return { ok: false, status: 500, json: async () => ({ error: 'boom' }) }}
    const q = new URLSearchParams(path.split('?')[1])
    return { ok: true, status: 200, json: async () => answers(q) }
  },
}))
vi.mock('@/config', () => ({ API_BASE: 'http://test/api' }))

// A controllable IntersectionObserver: scrolledToBottom() fires it.
let observed = []
class FakeObserver {
  constructor (cb, options) { this.cb = cb; this.options = options; observed.push(this) }
  observe () {}
  unobserve () {}
  takeRecords () { return [] }
  disconnect () { observed = observed.filter(o => o !== this) }
}
function scrolledToBottom () {
  for (const o of observed.filter(o => o.options?.rootMargin === '600px')) {o.cb([{ isIntersecting: true }])}
}

let wrapper = null
beforeEach(() => {
  calls.length = 0
  answers = q => (q.get('before_day') ? pages[1] : pages[0])
  failList = false
  pictureFails = false
  observed = []
  globalThis.IntersectionObserver = FakeObserver
  globalThis.URL.createObjectURL = vi.fn(() => 'blob:picture')
  globalThis.URL.revokeObjectURL = vi.fn()
  // The fixture's newest day is 2026-12-10.
  vi.useFakeTimers({ toFake: ['Date'], now: new Date('2026-12-10T20:00:00+02:00') })
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.useRealTimers()
})

async function open () {
  const { default: Page } = await import('./access-log.vue')
  wrapper = mount(Page, {
    attachTo: document.body,
    global: { plugins: [vuetify()], stubs: { VDialog: { props: ['modelValue'], template: '<div v-if="modelValue"><slot /></div>' } } },
  })
  await flushPromises()
  await flushPromises()
  return wrapper
}

const cells = (w, name) => w.findAll(`[data-test="${name}"]`).map(c => c.text())
const lists = () => calls.filter(c => c.startsWith('/access_log?')).map(c => Object.fromEntries(new URLSearchParams(c.split('?')[1])))

describe('Access log feed', () => {
  it('opens on the first branch with the whole log, newest first, grouped by day', async () => {
    const w = await open()
    expect(lists()).toEqual([{ branch_id: '3', filter: 'all', page_size: '60' }])
    expect(cells(w, 'day-title')).toEqual(['Today 2', 'Yesterday 1'])
    expect(cells(w, 'time')).toEqual(['18:01:38', '18:00:38', '19:00:38'])
    expect(cells(w, 'who')).toEqual(['Visitor', 'Mahdi Abbas', 'Visitor'])
    expect(cells(w, 'how')).toEqual(['Face', 'Face, door A', 'Face'])
    expect(cells(w, 'result')).toEqual(['Refused', 'Let in', 'Refused'])
    expect(w.findAll('[data-test="row"]').map(r => r.classes().includes('access-card--refused'))).toEqual([true, false, true])
    expect(w.find('table').exists()).toBe(false)
  })

  it('loads the next page when scrolled to the bottom, then says it is the end', async () => {
    const w = await open()
    expect(w.find('[data-test="load-more"]').exists()).toBe(true)
    scrolledToBottom()
    await flushPromises()
    expect(lists()[1]).toEqual({ branch_id: '3', filter: 'all', page_size: '60', before_day: '2026-12-09', before_entry: '11' })
    expect(cells(w, 'time')).toHaveLength(4)
    expect(cells(w, 'day-title')).toEqual(['Today 2', 'Yesterday 2'])
    expect(w.find('[data-test="end"]').text()).toBe('That is everything.')
    scrolledToBottom()
    await flushPromises()
    expect(lists()).toHaveLength(2, 'nothing more to ask for')
  })

  it('the Show more button loads the next page too', async () => {
    const w = await open()
    await w.find('[data-test="load-more"]').trigger('click')
    await flushPromises()
    expect(cells(w, 'time')).toHaveLength(4)
  })

  it('a page repeating a shown entry never doubles its card', async () => {
    answers = q => (q.get('before_day') ? { ...pages[1], entries: [...pages[0].entries.slice(0, 1), ...pages[1].entries] } : pages[0])
    const w = await open()
    await w.find('[data-test="load-more"]').trigger('click')
    await flushPromises()
    expect(cells(w, 'time')).toHaveLength(4)
  })

  it('filters on the server with the whole log\'s counts', async () => {
    const w = await open()
    const label = f => w.find(`[data-test="filter-${f}"]`).text()
    expect([label('all'), label('staff'), label('visitors'), label('refused')]).toEqual(['All 4', 'Staff 2', 'Visitors 2', 'Refused 2'])
    await w.find('[data-test="filter-refused"]').trigger('click')
    await flushPromises()
    expect(lists().at(-1)).toEqual({ branch_id: '3', filter: 'refused', page_size: '60' })
  })

  it('a day range sends from and to; a custom range uses the typed days', async () => {
    const w = await open()
    const vm = w.vm
    vm.rangePick = 'week'
    await flushPromises()
    expect(lists().at(-1)).toMatchObject({ from_day: '2026-12-04', to_day: '2026-12-10' })
    vm.rangePick = 'custom'
    await flushPromises()
    expect(lists().at(-1).from_day).toBeUndefined()
    await w.find('[data-test="from"] input').setValue('2026-12-08')
    await w.find('[data-test="to"] input').setValue('2026-12-01')
    await flushPromises()
    expect(lists().at(-1)).toMatchObject({ from_day: '2026-12-01', to_day: '2026-12-08' })
  })

  it('the name search waits for typing to stop', async () => {
    const w = await open()
    const before = lists().length
    await w.find('[data-test="search"] input').setValue('mah')
    await w.find('[data-test="search"] input').setValue('mahdi ')
    expect(lists()).toHaveLength(before)
    await new Promise(resolve => setTimeout(resolve, 100))
    expect(lists()).toHaveLength(before)
    await new Promise(resolve => setTimeout(resolve, 300))
    await flushPromises()
    expect(lists()).toHaveLength(before + 1)
    expect(lists().at(-1).q).toBe('mahdi')
  })

  it('an empty log says how entries get here; an empty filter says so', async () => {
    answers = () => ({ entries: [], tills: [], counts: { all: 0, staff: 0, visitors: 0, refused: 0 }, next: null })
    const w = await open()
    expect(w.find('[data-test="empty"]').text()).toContain('Nothing at the door yet.')
    expect(w.find('[data-test="empty"]').text()).toContain('every minute')
    await w.find('[data-test="filter-staff"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="empty"]').text()).toBe('No entries match these filters.')
  })

  it('a failed load shows the error', async () => {
    failList = true
    const w = await open()
    expect(w.find('[data-test="error"]').text()).toContain('boom')
  })

  it('a picture that fails to load leaves an empty frame', async () => {
    pictureFails = true
    const w = await open()
    expect(w.findAll('[data-test="thumb"]')).toHaveLength(1)
    expect(w.find('[data-test="thumb"] img').exists()).toBe(false)
  })

  it('pictures load only for entries that have one; others say it is coming', async () => {
    const w = await open()
    expect(calls.filter(c => c.includes('/picture'))).toEqual(['/access_log/13/picture'])
    expect(w.findAll('[data-test="row"]')[1].text()).toContain('Coming')
  })

  it('while a till still brings the history, says so and the end of the feed is not the end', async () => {
    const tills = [{ ...pages[0].tills[0], status: { ...pages[0].tills[0].status, history_done: false, history_oldest_day: '2026-09-03' } }]
    answers = q => ({ ...(q.get('before_day') ? pages[1] : pages[0]), tills })
    const w = await open()
    expect(cells(w, 'till-status-muted')).toEqual(['CT is still bringing older entries from the machine, back to 03/09/2026 so far.'])
    await w.find('[data-test="load-more"]').trigger('click')
    await flushPromises()
    expect(w.find('[data-test="end"]').text()).toBe('Older entries are still on the way from the machine.')
  })

  it('says what each till last reported, from the real answer', async () => {
    const w = await open()
    expect(w.find('[data-test="till-status-ok"]').text()).toBe('CT read the machine at 10/12 18:05.')
  })
})

describe('Picture viewer', () => {
  async function openViewer () {
    const w = await open()
    await w.find('[data-test="thumb"]').trigger('click')
    await flushPromises()
    return w
  }

  it('opens big with who, when and the result', async () => {
    const w = await openViewer()
    expect(w.find('[data-test="full-picture"]').attributes('src')).toBe('blob:picture')
    expect(w.find('[data-test="viewer-title"]').text()).toBe('Visitor')
    expect(w.find('[data-test="viewer"]').text()).toContain('Today, 18:01:38, Face')
    expect(w.find('[data-test="viewer"]').text()).toContain('Refused')
    await w.find('[data-test="viewer-close"]').trigger('click')
    expect(w.find('[data-test="viewer"]').exists()).toBe(false)
  })

  it('zooms in and out with the buttons and keys, and fits again', async () => {
    const w = await openViewer()
    const zoom = () => w.find('[data-test="zoom"]').text()
    const style = () => w.find('[data-test="full-picture"]').attributes('style')
    expect(zoom()).toBe('100%')
    expect(w.find('[data-test="zoom-out"]').attributes('disabled')).toBeDefined()
    await w.find('[data-test="zoom-in"]').trigger('click')
    expect(zoom()).toBe('125%')
    expect(style()).toContain('scale(1.25)')
    await w.find('[data-test="viewer"]').trigger('keydown', { key: '+' })
    expect(zoom()).toBe('156%')
    await w.find('[data-test="viewer"]').trigger('keydown', { key: '-' })
    expect(zoom()).toBe('125%')
    await w.find('[data-test="zoom-fit"]').trigger('click')
    expect(zoom()).toBe('100%')
    await w.find('[data-test="viewer-frame"]').trigger('wheel', { deltaY: -100 })
    expect(zoom()).toBe('125%')
    await w.find('[data-test="viewer"]').trigger('keydown', { key: '0' })
    expect(zoom()).toBe('100%')
    await w.find('[data-test="viewer-frame"]').trigger('dblclick')
    expect(zoom()).toBe('250%')
  })

  it('steps through the loaded pictures', async () => {
    answers = q => {
      const p = q.get('before_day') ? pages[1] : pages[0]
      return { ...p, entries: p.entries.map(e => ({ ...e, picture_ready: true })) }
    }
    const w = await openViewer()
    expect(w.find('[data-test="viewer-prev"]').attributes('disabled')).toBeDefined()
    expect(w.find('[data-test="viewer"]').text()).toContain('1 / 3')
    await w.find('[data-test="zoom-in"]').trigger('click')
    await w.find('[data-test="viewer-next"]').trigger('click')
    expect(w.find('[data-test="viewer-title"]').text()).toBe('Mahdi Abbas')
    expect(w.find('[data-test="zoom"]').text()).toBe('100%', 'a new picture starts fitted')
    await w.find('[data-test="viewer"]').trigger('keydown', { key: 'ArrowRight' })
    await flushPromises()
    expect(w.find('[data-test="viewer"]').text()).toContain('3 / 4', 'the last one loaded the next page')
    await w.find('[data-test="viewer"]').trigger('keydown', { key: 'ArrowLeft' })
    expect(w.find('[data-test="viewer-title"]').text()).toBe('Mahdi Abbas')
  })
})
