import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'

const updateBranchSettings = vi.fn()
vi.mock('@/composables/useBranchSettings', () => ({ useBranchSettings: () => ({ updateBranchSettings }) }))
const notify = { success: vi.fn(), error: vi.fn(), info: vi.fn() }
vi.mock('@/composables/useNotify', () => ({ useNotify: () => notify }))

const { default: PaymentReminderSettings } = await import('./PaymentReminderSettings.vue')

const stored = '{"enabled":true,"logo":"","badge":"CANCELLATION WARNING","title":"VPS hosting","subtitle":"2 months unpaid: $80","message":"Past due since 01/11/2026","lock_seconds":10,"print_delay_seconds":0}'

let wrapper = null
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.clearAllMocks()
})

function show (props = {}) {
  wrapper = mount(PaymentReminderSettings, { props: { branchId: 7, ...props }, global: { plugins: [vuetify()] } })
  return wrapper
}

describe('PaymentReminderSettings', () => {
  it('previews the stored card as the cashier will see it', () => {
    show({ value: stored })
    const preview = wrapper.find('[data-test=pr-preview]').text()
    expect(preview).toContain('CANCELLATION WARNING')
    expect(preview).toContain('VPS hosting')
    expect(preview).toContain('2 months unpaid: $80')
    expect(preview).toContain('Past due since 01/11/2026')
    expect(wrapper.find('[data-test=pr-preview-stop]').exists()).toBe(false)
  })

  it('previews the countdown to the stop date', () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 11, 8, 15))
    show({ value: stored.replace('}', ',"stop_date":"2026-12-20"}') })
    expect(wrapper.find('[data-test=pr-preview-stop]').text()).toBe('This till stops working in 12 days, on 20/12/2026.')
    vi.useRealTimers()
  })

  it('previews the second line counted from the unpaid-since date', () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 11, 13, 15))
    show({ value: stored.replace('}', ',"unpaid_since":"2026-11-02"}') })
    expect(wrapper.find('[data-test=pr-preview-subtitle]').text()).toBe('2 months due')
    vi.useRealTimers()
  })

  it('previews the months due, never the amount, on the card', () => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 11, 13, 15))
    show({ value: stored.replace('}', ',"unpaid_since":"2026-11-02","amount_due_cents":4148}') })
    expect(wrapper.find('[data-test=pr-amount-due] input').element.value).toBe('41.48')
    expect(wrapper.find('[data-test=pr-preview-subtitle]').text()).toBe('2 months due')
    expect(wrapper.find('[data-test=pr-preview]').text()).not.toContain('41.48')
    vi.useRealTimers()
  })

  it('turns it on with the typed card and sends it to the branch', async () => {
    updateBranchSettings.mockResolvedValue({})
    show()
    await wrapper.find('[data-test=pr-enabled] input').setValue(true)
    await wrapper.find('[data-test=pr-title] input').setValue('VPS hosting')
    await wrapper.find('[data-test=pr-subtitle] input').setValue('2 months unpaid: $80')
    await wrapper.find('[data-test=pr-message] textarea').setValue('Past due since 01/11/2026')
    await wrapper.find('[data-test=pr-amount-due] input').setValue('41.48')
    await wrapper.find('[data-test=pr-save]').trigger('click')
    await flushPromises()
    expect(updateBranchSettings).toHaveBeenCalledTimes(1)
    const [branchId, payload] = updateBranchSettings.mock.calls[0]
    expect(branchId).toBe(7)
    expect(JSON.parse(payload.payment_reminder)).toMatchObject({
      enabled: true, badge: 'CANCELLATION WARNING', title: 'VPS hosting', subtitle: '2 months unpaid: $80', message: 'Past due since 01/11/2026', amount_due_cents: 4148,
    })
    expect(wrapper.emitted('saved')[0][0]).toBe(payload.payment_reminder)
  })

  it('turning it off sends an empty value', async () => {
    updateBranchSettings.mockResolvedValue({})
    show({ value: stored })
    await wrapper.find('[data-test=pr-enabled] input').setValue(false)
    await wrapper.find('[data-test=pr-save]').trigger('click')
    await flushPromises()
    expect(updateBranchSettings).toHaveBeenCalledWith(7, { payment_reminder: '' })
  })

  it('shows the server\'s refusal', async () => {
    updateBranchSettings.mockRejectedValue(new Error('payment reminder: the logo is too big'))
    show({ value: stored })
    await wrapper.find('[data-test=pr-save]').trigger('click')
    await flushPromises()
    expect(notify.error).toHaveBeenCalledWith('payment reminder: the logo is too big')
  })
})
