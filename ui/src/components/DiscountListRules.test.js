import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'

globalThis.visualViewport ??= { width: 1024, height: 768, offsetTop: 0, offsetLeft: 0, scale: 1, addEventListener () {}, removeEventListener () {} }

const calls = []
const errors = []
let groups = []
vi.mock('@/composables/useApi', () => ({
  authFetch: async (url, options = {}) => {
    const path = String(url).replace('http://test/api', '')
    const body = options.body ? JSON.parse(options.body) : null
    calls.push({ path, method: options.method ?? 'GET', body })
    if (path === '/sale_options') {return { ok: true, json: async () => ({ sale_option: { id: 20 + body.sort_order, ...body } }) }}
    if (path === '/attribute_values') {return { ok: true, json: async () => ({ values: [] }) }}
    if (options.method === 'PUT') {groups = body.groups}
    return { ok: true, json: async () => ({ groups }) }
  },
}))
vi.mock('@/config', () => ({ API_BASE: 'http://test/api' }))
vi.mock('@/composables/useNotify', () => ({ useNotify: () => ({ success: vi.fn(), error: m => errors.push(m) }) }))
vi.mock('@/i18n', () => ({ t: (s, v = {}) => s.replace(/\{(\w+)\}/g, (_, k) => v[k]) }))

const { default: DiscountListRules } = await import('./DiscountListRules.vue')

let wrapper
beforeEach(() => {
  calls.length = 0
  errors.length = 0
  groups = []
})
afterEach(() => { wrapper?.unmount(); document.body.innerHTML = '' })

async function open () {
  wrapper = mount(DiscountListRules, {
    props: {
      listId: 3, canEdit: true,
      saleOptions: [{ id: 1, name: 'Summer', sort_order: 1 }, { id: 2, name: 'Winter', sort_order: 2 }],
      deals: [{ id: 9, name: '$10 each', kind: 'bundle_price', buy_qty: 1, bundle_price: 1000 }],
    },
    global: { plugins: [vuetify()] }, attachTo: document.body,
  })
  await flushPromises()
  return wrapper.vm.$.setupState
}

it('lady pants on a 50% rail or a $10 rail: makes the stands, saves the rule, shows it', async () => {
  const state = await open()
  state.openRule(-1, -1)
  await flushPromises()
  expect(document.body.textContent).toContain('Ask the cashier which stand it is from')
  Object.assign(state.form, {
    name: 'Lady pants', name_words: ['pants'], overPrice: '10', discount: '50', ask: true,
    choices: [{ option: '50% stand', dealId: 0, percent: '50' }, { option: '$10 stand', dealId: 9, percent: '' }],
  })
  await state.applyRule()
  expect(errors).toEqual([])
  expect(calls.filter(c => c.method === 'POST').map(c => c.body)).toEqual([
    { name: '50% stand', sort_order: 10 }, { name: '$10 stand', sort_order: 11 },
  ])
  await state.save()
  await flushPromises()
  const rule = calls.find(c => c.method === 'PUT').body.groups[0].rules[0]
  expect(rule).toMatchObject({ name_words: ['pants'], over_price: 1000, max_price: 0, discount: 50, ask_options: true, all_products: false })
  expect(rule.options).toMatchObject([
    { sale_option_id: 30, discount: 50, deal_id: 0 }, { sale_option_id: 31, discount: 0, deal_id: 9 },
  ])
  const text = wrapper.text()
  expect(text).toContain('Asks: 50% stand: 50%, $10 stand: $10 each')
  expect(text).toContain('Name: pants')
  expect(text).toContain('Price: above $10')

  // Opened again, the dialog has what was saved.
  state.openRule(0, 0)
  await flushPromises()
  expect(state.form.ask).toBe(true)
  expect(state.form.overPrice).toBe('10')
  expect(state.form.choices.map(c => [c.option, c.dealId, c.percent])).toEqual([['50% stand', 0, '50'], ['$10 stand', 9, '']])
})

it('a season rule keeps working as before, and asks nothing', async () => {
  const state = await open()
  state.openRule(-1, -1)
  Object.assign(state.form, { code_prefixes: ['CA'], discount: '20', choices: [{ option: 'Summer', dealId: 0, percent: '50' }] })
  await state.applyRule()
  expect(calls.some(c => c.method === 'POST')).toBe(false)
  expect(state.groups[0].rules[0]).toMatchObject({ ask_options: false, options: [{ sale_option_id: 1, discount: 50, deal_id: 0 }] })
  expect(wrapper.vm.$.setupState.discountText(state.groups[0].rules[0])).toBe('20%, Summer: 50%')
})

it('asking with nothing to pick is stopped, and a deal rule drops its choices', async () => {
  const state = await open()
  state.openRule(-1, -1)
  Object.assign(state.form, { name_words: ['bra'], ask: true })
  await state.applyRule()
  expect(errors).toEqual(['Add the choices the cashier picks from.'])
  Object.assign(state.form, { dealId: 9, choices: [{ option: 'Summer', dealId: 0, percent: '50' }] })
  await state.applyRule()
  expect(state.groups[0].rules[0]).toMatchObject({ deal_id: 9, options: [], ask_options: false })
})
