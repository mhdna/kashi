import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'
import fixture from '@/utils/testdata/email_report_preview_split.json'

globalThis.visualViewport ??= { width: 1024, height: 768, offsetTop: 0, offsetLeft: 0, scale: 1, addEventListener () {}, removeEventListener () {} }

let settings = {}
const previews = []
const sends = []
const saves = []
vi.mock('@/composables/useEmailReports', () => ({
  useEmailReports: () => ({
    getEmailSettings: async () => ({ configured: true, settings }),
    previewEmailReport: async params => { previews.push(params); return fixture },
    sendEmailReport: async (params, recipients) => { sends.push({ params, recipients }); return { recipients } },
    listEmailReportShifts: async () => [],
    listEmailReportRecipients: async () => ({ recipients: [], last: [] }),
    listEmailReportRegisters: async () => [{ id: 1, branch_id: 10, branch_name: 'Centro', code: 'CT1' }],
    saveEmailSchedule: async (id, body) => { saves.push({ id, body }); return { id: id ?? 5, ...body } },
  }),
}))
vi.mock('@/composables/useNotify', () => ({ useNotify: () => ({ success: vi.fn(), error: vi.fn() }) }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => ({ canViewPage: () => true }) }))

const { default: SendEmailReportDialog } = await import('./SendEmailReportDialog.vue')
const { default: EmailScheduleDialog } = await import('./EmailScheduleDialog.vue')

const stubs = { DateField: true, DateRangePicker: true }
let wrapper
beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  settings = { email_attachment_format: 'xlsx', email_default_recipients: 'a@x.com', email_split_by_register: true }
  previews.length = 0
  sends.length = 0
  saves.length = 0
})
afterEach(() => { wrapper?.unmount(); document.body.innerHTML = ''; vi.useRealTimers() })

async function openDialog (component, props = {}) {
  wrapper = mount(component, { props: { modelValue: false, ...props }, global: { plugins: [vuetify()], stubs }, attachTo: document.body })
  await wrapper.setProps({ modelValue: true })
  await flushPromises()
  await vi.advanceTimersByTimeAsync(300)
  await flushPromises()
  return wrapper.vm.$.setupState
}

function splitSwitch () {
  return [...document.querySelectorAll('.v-switch, .v-checkbox')].find(el => el.textContent.includes('One file per register'))
}

describe('send dialog', () => {
  it('the reported case: starts from Settings\' split, previews and sends it', async () => {
    const state = await openDialog(SendEmailReportDialog)
    expect(splitSwitch()).toBeTruthy()
    expect(splitSwitch().querySelector('input').checked).toBe(true)
    expect(previews.at(-1)).toMatchObject({ format: 'xlsx', split_by_register: true })
    expect(document.body.textContent).toMatch(/4 invoices, net \$100[.,]00, 3 files, one per register/)
    await state.send()
    expect(sends[0].params).toMatchObject({ split_by_register: true, format: 'xlsx' })
  })

  it('switching it off sends one file', async () => {
    const state = await openDialog(SendEmailReportDialog)
    splitSwitch().querySelector('input').click()
    await flushPromises()
    expect(state.splitByRegister).toBe(false)
    await vi.advanceTimersByTimeAsync(300)
    await flushPromises()
    expect(previews.at(-1).split_by_register).toBe(false)
    await state.send()
    expect(sends[0].params.split_by_register).toBe(false)
  })

  it('Settings off starts off', async () => {
    settings = { ...settings, email_split_by_register: false }
    await openDialog(SendEmailReportDialog)
    expect(splitSwitch().querySelector('input').checked).toBe(false)
    expect(previews.at(-1).split_by_register).toBe(false)
  })
})

describe('schedule dialog', () => {
  it('a new schedule starts from Settings and saves its choice', async () => {
    const state = await openDialog(EmailScheduleDialog, { schedule: null })
    expect(splitSwitch().querySelector('input').checked).toBe(true)
    await state.save()
    expect(saves[0].body).toMatchObject({ split_by_register: true, format: 'xlsx' })
  })

  it('an existing schedule keeps its own choice, whatever Settings says', async () => {
    const schedule = {
      id: 9, name: 'Nightly', period: 'today', format: 'xlsx', register_ids: [], frequency: 'daily', at_minute: 1320,
      weekdays: [], month_day: 1, recipients: 'a@x.com', bcc: '', note: '', skip_empty: true, enabled: true, split_by_register: false,
    }
    const state = await openDialog(EmailScheduleDialog, { schedule })
    expect(splitSwitch().querySelector('input').checked).toBe(false)
    splitSwitch().querySelector('input').click()
    await flushPromises()
    await state.save()
    expect(saves[0]).toMatchObject({ id: 9, body: { split_by_register: true } })
  })
})
