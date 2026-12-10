import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import fixture from '@/test/fixtures/salesperson_with_photo.json'
import { vuetify } from '@/test/vuetify'

const api = {
  setBranchSalespersonPhoto: vi.fn(async () => ({})),
  deleteBranchSalespersonPhoto: vi.fn(async () => ({})),
  fetchBranchSalespersonPhotoUrl: vi.fn(async () => 'blob:face'),
}
vi.mock('@/composables/useBranchSalespersons', () => ({ useBranchSalespersons: () => api }))
const notify = { success: vi.fn(), error: vi.fn() }
vi.mock('@/composables/useNotify', () => ({ useNotify: () => notify }))
const resize = vi.fn(async () => new Blob(['jpeg'], { type: 'image/jpeg' }))
vi.mock('@/utils/staffPhoto', async importOriginal => ({ ...(await importOriginal()), resizeStaffPhoto: (...a) => resize(...a) }))

globalThis.visualViewport ??= { width: 1024, height: 768, offsetLeft: 0, offsetTop: 0, scale: 1, addEventListener () {}, removeEventListener () {} }
globalThis.ResizeObserver ??= class { observe () {} unobserve () {} disconnect () {} }
URL.revokeObjectURL ??= () => {}

async function mountCell (person, canEdit = true) {
  const { default: Cell } = await import('./StaffPhotoCell.vue')
  const wrapper = mount(Cell, { props: { person, canEdit }, attachTo: document.body, global: { plugins: [vuetify()] } })
  await flushPromises()
  return wrapper
}

async function openMenu (wrapper) {
  await wrapper.find('[data-test="photo-menu"]').trigger('click')
  await vi.waitFor(() => expect(document.body.querySelector('[data-test="choose"]')).not.toBeNull())
}

function pickFile (wrapper, file) {
  const input = wrapper.find('[data-test="file"]')
  Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
  return input.trigger('change')
}

describe('StaffPhotoCell', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    document.body.innerHTML = ''
  })

  // The salesperson exactly as kashi's API returns it after an upload
  // (written by api/salesperson_photo_test.go).
  it('shows the photo of a person kashi says has one, and offers to remove it', async () => {
    const wrapper = await mountCell(fixture)
    expect(api.fetchBranchSalespersonPhotoUrl).toHaveBeenCalledWith(fixture.id)
    expect(wrapper.find('[data-test="avatar"] .v-img').exists()).toBe(true)
    await openMenu(wrapper)
    expect(document.body.querySelector('[data-test="remove"]')).not.toBeNull()
    expect(document.body.querySelector('[data-test="choose"]').textContent).toContain('Replace photo')
    wrapper.unmount()
  })

  it('says when the photo was taken from a punch, and only then', async () => {
    expect(fixture.photo_source).toBe('upload')
    const uploaded = await mountCell(fixture)
    expect(uploaded.find('[data-test="from-punch"]').exists()).toBe(false)
    uploaded.unmount()
    const punched = await mountCell({ ...fixture, photo_source: 'punch' })
    expect(punched.find('[data-test="from-punch"]').text()).toBe('From a punch')
    await openMenu(punched)
    expect(document.body.querySelector('[data-test="choose"]').textContent).toContain('Replace photo')
    punched.unmount()
    const none = await mountCell({ ...fixture, photo_sha: '', photo_source: '' })
    expect(none.find('[data-test="from-punch"]').exists()).toBe(false)
    none.unmount()
  })

  it('shows a plain avatar and only "Add photo" without one', async () => {
    const wrapper = await mountCell({ ...fixture, photo_sha: '' })
    expect(api.fetchBranchSalespersonPhotoUrl).not.toHaveBeenCalled()
    expect(wrapper.find('[data-test="avatar"] .v-img').exists()).toBe(false)
    await openMenu(wrapper)
    expect(document.body.querySelector('[data-test="remove"]')).toBeNull()
    expect(document.body.querySelector('[data-test="choose"]').textContent).toContain('Add photo')
    wrapper.unmount()
  })

  it('has no menu for someone who cannot edit', async () => {
    const wrapper = await mountCell(fixture, false)
    expect(wrapper.find('[data-test="photo-menu"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('resizes a picked photo, uploads it for this person, and asks the list to reload', async () => {
    const wrapper = await mountCell({ ...fixture, photo_sha: '' })
    const file = new File(['x'], 'rama.jpg', { type: 'image/jpeg' })
    await pickFile(wrapper, file)
    await flushPromises()
    expect(resize).toHaveBeenCalledWith(file)
    expect(api.setBranchSalespersonPhoto).toHaveBeenCalledWith(fixture.id, expect.any(Blob))
    expect(notify.success).toHaveBeenCalled()
    expect(wrapper.emitted('changed')).toHaveLength(1)
    wrapper.unmount()
  })

  it('refuses a non-photo without uploading', async () => {
    const wrapper = await mountCell(fixture)
    await pickFile(wrapper, new File(['x'], 'cv.pdf', { type: 'application/pdf' }))
    await flushPromises()
    expect(api.setBranchSalespersonPhoto).not.toHaveBeenCalled()
    expect(notify.error).toHaveBeenCalledWith('The photo must be a JPEG or PNG image')
    expect(wrapper.emitted('changed')).toBeUndefined()
    wrapper.unmount()
  })

  it('shows the server error and does not reload when the upload fails', async () => {
    api.setBranchSalespersonPhoto.mockRejectedValueOnce(new Error('the photo is too small (under 120 pixels on a side)'))
    const wrapper = await mountCell(fixture)
    await pickFile(wrapper, new File(['x'], 'a.jpg', { type: 'image/jpeg' }))
    await flushPromises()
    expect(notify.error).toHaveBeenCalledWith('the photo is too small (under 120 pixels on a side)')
    expect(wrapper.emitted('changed')).toBeUndefined()
    wrapper.unmount()
  })

  it('removes the photo', async () => {
    const wrapper = await mountCell(fixture)
    await openMenu(wrapper)
    document.body.querySelector('[data-test="remove"]').click()
    await flushPromises()
    expect(api.deleteBranchSalespersonPhoto).toHaveBeenCalledWith(fixture.id)
    expect(wrapper.emitted('changed')).toHaveLength(1)
    wrapper.unmount()
  })

  it('reloads the picture when the photo changes', async () => {
    const wrapper = await mountCell(fixture)
    await wrapper.setProps({ person: { ...fixture, photo_sha: 'ffffffffffffffff' } })
    await flushPromises()
    expect(api.fetchBranchSalespersonPhotoUrl).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
