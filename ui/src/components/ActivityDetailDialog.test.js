import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'

const shift = {
  closing_person_name: 'Ahmad', opened_at: { Valid: true, Time: '2026-12-09T08:00:00Z' }, closed_at: { Valid: true, Time: '2026-12-09T19:55:00Z' },
  opening_float_usd: 0, opening_float_lbp: 0,
  expected_usd: 41_000, counted_usd: 40_000, variance_usd: -1000,
  expected_lbp: 3_520_000, counted_lbp: 0, variance_lbp: -3_520_000,
  expected_visa: 0, counted_visa: 0, variance_visa: 0,
  expected_whish: 10_689, counted_whish: 10_689, variance_whish: 0,
}
vi.mock('@/composables/useApi', () => ({ authFetch: async () => ({ ok: true, status: 200, json: async () => ({ shift }), blob: async () => new Blob() }) }))
const { default: ActivityDetailDialog } = await import('./ActivityDetailDialog.vue')

globalThis.visualViewport ??= { width: 1024, height: 768, offsetLeft: 0, offsetTop: 0, scale: 1, addEventListener () {}, removeEventListener () {} }

let wrapper = null
afterEach(() => { wrapper?.unmount(); document.body.innerHTML = '' })

describe('ActivityDetailDialog', () => {
  it('the reported case: a shift closed short is black on white, with only its amounts in red', async () => {
    setActivePinia(createPinia())
    wrapper = mount(ActivityDetailDialog, {
      attachTo: document.body,
      props: { modelValue: false, canResolve: true, item: { id: 1, activity: 'shift_closed', kind: 'shift_closed', branch_name: 'Centro', amount: -1000, currency_code: 'USD', pinned: true, synced_at: '2026-12-09T19:55:00Z' } },
      global: { plugins: [vuetify()] },
    })
    await wrapper.setProps({ modelValue: true })
    await flushPromises()
    const card = document.body.querySelector('.v-dialog .v-card')
    expect(card.querySelector('.v-card-title').className).not.toMatch(/detail-head|bg-/)
    const rows = [...card.querySelectorAll('tbody tr')].map(tr => [...tr.children].map(td => td.textContent.trim()))
    expect(rows).toHaveLength(4)
    expect(rows[0]).toEqual(['USD', '$410', '$400', '-$10'])
    expect(rows[3].at(-1)).toBe('-')
    expect(card.textContent).not.toMatch(/[·—–−]/)
    expect(card.textContent).toContain('Mark resolved')
  })
})
