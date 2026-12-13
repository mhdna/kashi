import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { vuetify } from '@/test/vuetify'

const sendCommand = vi.fn()
vi.mock('@/composables/useBranchCommands', () => ({ useBranchCommands: () => ({ sendCommand }) }))
const notify = { success: vi.fn(), error: vi.fn(), info: vi.fn() }
vi.mock('@/composables/useNotify', () => ({ useNotify: () => notify }))

const { default: TillOnlyStaff } = await import('./TillOnlyStaff.vue')

const registers = [{ id: 3, name: 'TB till', reported_settings: { till_only_staff: [{ id: 2, name: 'Ahmad Robaie', sales: 15 }, { id: 4, name: 'Lama D', sales: 2 }] } }]
const people = [{ id: 7, name: 'Ahmad Manager' }, { id: 12, name: 'Lama Dakdouk' }, { id: 13, name: 'Lama Dib' }]

let wrapper = null
afterEach(() => {
  wrapper?.unmount()
  wrapper = null
  vi.clearAllMocks()
})

function show (props = {}) {
  wrapper = mount(TillOnlyStaff, { props: { branchId: 9, registers, people, ...props }, global: { plugins: [vuetify()] } })
  return wrapper
}

describe('TillOnlyStaff', () => {
  it('lists the till\'s own staff with their sales', () => {
    show()
    const ahmad = wrapper.find('[data-test=till-only-2]').text()
    expect(ahmad).toContain('Ahmad Robaie')
    expect(ahmad).toContain('TB till')
    expect(ahmad).toContain('15')
    expect(wrapper.find('[data-test=till-only-4]').text()).toContain('Lama D')
  })

  it('shows nothing when no till has staff of its own', () => {
    show({ registers: [{ id: 3, reported_settings: {} }] })
    expect(wrapper.find('[data-test=till-only-staff]').exists()).toBe(false)
  })

  it('merges into the picked person on that till only', async () => {
    sendCommand.mockResolvedValue([])
    show()
    // Ahmad starts on the likely match; Lama has two candidates, so none.
    const lamaMerge = wrapper.find('[data-test=till-only-4] [data-test=till-only-merge]')
    expect(lamaMerge.attributes('disabled')).toBeDefined()
    await wrapper.find('[data-test=till-only-2] [data-test=till-only-merge]').trigger('click')
    await flushPromises()
    expect(sendCommand).toHaveBeenCalledWith(9, 'merge_salesperson', { local_id: 2, salesperson_id: 7 }, 3)
    expect(wrapper.find('[data-test=till-only-2] [data-test=till-only-sent]').exists()).toBe(true)
    expect(notify.success).toHaveBeenCalledWith('Ahmad Robaie will be merged into Ahmad Manager')
  })

  it('says why when kashi refuses, and lets the admin try again', async () => {
    sendCommand.mockRejectedValue(new Error('that salesperson isn\'t on this branch'))
    show()
    await wrapper.find('[data-test=till-only-2] [data-test=till-only-merge]').trigger('click')
    await flushPromises()
    expect(notify.error).toHaveBeenCalledWith('that salesperson isn\'t on this branch')
    expect(wrapper.find('[data-test=till-only-2] [data-test=till-only-merge]').exists()).toBe(true)
  })

  it('can\'t merge without edit rights', () => {
    show({ canEdit: false })
    expect(wrapper.find('[data-test=till-only-2] [data-test=till-only-merge]').attributes('disabled')).toBeDefined()
  })
})
