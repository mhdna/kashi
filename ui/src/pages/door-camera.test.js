import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'

// The Door camera page against the answers GET /door_camera gives
// (api/door_camera.go): 202 while waiting, a JPEG with X-Frame-At.

let answer
let made = 0
vi.mock('@/composables/useApi', () => ({
  authFetch: async url => {
    const path = String(url).replace('http://test/api', '')
    if (path.startsWith('/branches')) {return { ok: true, status: 200, json: async () => ({ branches: [{ id: 1, name: 'Centro' }] }) }}
    return answer()
  },
}))
vi.mock('@/config', () => ({ API_BASE: 'http://test/api' }))

function frame (at) {
  return { ok: true, status: 200, headers: new Headers({ 'X-Frame-At': at }), blob: async () => new Blob(['jpg']) }
}
const waiting = { ok: true, status: 202, headers: new Headers(), json: async () => ({ waiting: true, error: '' }) }

let wrapper = null
beforeEach(() => {
  made = 0
  answer = () => waiting
  globalThis.URL.createObjectURL = vi.fn(() => `blob:${++made}`)
  globalThis.URL.revokeObjectURL = vi.fn()
  vi.useFakeTimers({ now: new Date('2026-12-12T21:00:00+02:00') })
})
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.useRealTimers()
})

async function open () {
  const { default: Page } = await import('./door-camera.vue')
  wrapper = mount(Page, { global: { plugins: [vuetify()] } })
  await flushPromises()
  return wrapper
}
async function wait (ms) {
  await vi.advanceTimersByTimeAsync(ms)
  await flushPromises()
}
const status = () => wrapper.get('[data-test="status"]').text()
const img = () => wrapper.find('[data-test="frame"] img')

describe('Door camera page', () => {
  it('waits, then shows the first frame live', async () => {
    await open()
    await wait(600)
    expect(status()).toBe('Starting the camera through the till')
    expect(img().exists()).toBe(false)
    answer = () => frame('2026-12-12T19:00:01Z')
    await wait(600)
    expect(status()).toBe('Live')
    expect(img().attributes('src')).toBe('blob:1')
  })

  // Centro, 2026-12-12: about a frame a second with gaps; between frames the
  // page went red ("No picture yet") and dimmed the picture.
  it('stays live with the picture shown between frames, long after opening', async () => {
    await open()
    await wait(20_000)
    expect(status()).toContain('No picture yet')
    let n = 0
    answer = () => frame(`2026-12-12T19:00:${String(10 + Math.floor(n++ / 3)).padStart(2, '0')}Z`)
    for (let i = 0; i < 12; i++) {
      await wait(500)
      expect(status()).toBe('Live')
      expect(img().classes()).not.toContain('door-stale')
    }
    // The same frame again is not swapped in.
    expect(made).toBeGreaterThan(Number(img().attributes('src').slice(5)))
    // A gap: still the old 200 frame, or a 202, keeps the picture, briefly live.
    answer = () => waiting
    await wait(3000)
    expect(status()).toBe('Live')
    expect(img().exists()).toBe(true)
    await wait(3000)
    expect(status()).toBe('Paused, waiting for the till')
    expect(img().classes()).toContain('door-stale')
  })
})
