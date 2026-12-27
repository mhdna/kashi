import { mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { vuetify } from '@/test/vuetify'
import PreparingState from './PreparingState.vue'

vi.mock('@/composables/useApi', () => ({ NO_INTERNET_MESSAGE: 'No internet here.', SERVER_DOWN_MESSAGE: 'Back soon.' }))
const { default: ServerDownState } = await import('./ServerDownState.vue')

let wrapper = null
beforeEach(() => vi.useFakeTimers())
afterEach(() => { wrapper?.unmount(); vi.useRealTimers() })
const show = props => (wrapper = mount(ServerDownState, { props, global: { plugins: [vuetify()] } }))

describe('ServerDownState', () => {
  it('while the site updates: a title and a line, no picture, and no reload button to lose the page', () => {
    const w = show({ updating: true, overlay: true })
    expect(w.find('h1').text()).toBe('Updating Kashi Cloud')
    expect(w.find('p').text()).toBe('Back in a few seconds.')
    expect(w.findAll('.v-icon, svg, img, button')).toHaveLength(0)
  })

  it('says so when it takes over a minute', async () => {
    const w = show({ updating: true })
    vi.advanceTimersByTime(60_000)
    await nextTick()
    expect(w.find('p').text()).toBe('Taking longer than usual. Still checking…')
  })

  it('down or offline: its own words, and a button to try again', () => {
    expect(show({}).text()).toContain('Back soon.')
    expect(wrapper.find('button').text()).toBe('Try again')
    wrapper.unmount()
    expect(show({ offline: true, updating: true }).find('h1').text()).toBe('No internet')
  })
})

describe('PreparingState', () => {
  it('is a line of text ending in three dots, once', () => {
    for (const [title, shown] of [['', 'Loading...'], ['Loading clients', 'Loading clients...'], ['Preparing…', 'Preparing...'], ['Loading...', 'Loading...']]) {
      expect(mount(PreparingState, { props: { title } }).text()).toBe(shown)
    }
  })

  it('small, is only the dots, and still tells a screen reader what', () => {
    const w = mount(PreparingState, { props: { title: 'Loading', small: true } })
    expect(w.text()).toBe('...')
    expect(w.find('span').attributes('aria-label')).toBe('Loading...')
  })
})
