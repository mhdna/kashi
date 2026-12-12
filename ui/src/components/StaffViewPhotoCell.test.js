import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import fixture from '@/test/fixtures/salesperson_with_view_photo.json'
import { vuetify } from '@/test/vuetify'

const api = {
  setBranchSalespersonViewPhoto: vi.fn(async () => ({})),
  deleteBranchSalespersonViewPhoto: vi.fn(async () => ({})),
  fetchBranchSalespersonViewPhotoUrl: vi.fn(async () => 'blob:avatar'),
  setBranchSalespersonPhoto: vi.fn(),
  deleteBranchSalespersonPhoto: vi.fn(),
  fetchBranchSalespersonPhotoUrl: vi.fn(),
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
  const { default: Cell } = await import('./StaffViewPhotoCell.vue')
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

function faceApiUntouched () {
  expect(api.setBranchSalespersonPhoto).not.toHaveBeenCalled()
  expect(api.deleteBranchSalespersonPhoto).not.toHaveBeenCalled()
  expect(api.fetchBranchSalespersonPhotoUrl).not.toHaveBeenCalled()
}

describe('StaffViewPhotoCell', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    vi.clearAllMocks()
    document.body.innerHTML = ''
  })

  // The salesperson exactly as kashi's API returns it after an upload
  // (written by api/salesperson_view_photo_test.go).
  it('shows the viewing picture of a person kashi says has one, in black and white', async () => {
    expect(fixture.view_photo_sha).toMatch(/^[0-9a-f]{16}$/)
    const wrapper = await mountCell(fixture)
    expect(api.fetchBranchSalespersonViewPhotoUrl).toHaveBeenCalledWith(fixture.id)
    expect(wrapper.find('[data-test="avatar"] .staff-view-photo-img').exists()).toBe(true)
    await openMenu(wrapper)
    expect(document.body.querySelector('[data-test="remove"]')).not.toBeNull()
    expect(document.body.querySelector('[data-test="choose"]').textContent).toContain('Replace picture')
    faceApiUntouched()
    wrapper.unmount()
  })

  // A face photo for the machine is not a viewing picture.
  it('ignores the face photo: only view_photo_sha counts', async () => {
    const wrapper = await mountCell({ ...fixture, view_photo_sha: '', photo_sha: 'abcdabcdabcdabcd', photo_source: 'upload' })
    expect(api.fetchBranchSalespersonViewPhotoUrl).not.toHaveBeenCalled()
    expect(wrapper.find('[data-test="avatar"] .v-img').exists()).toBe(false)
    await openMenu(wrapper)
    expect(document.body.querySelector('[data-test="remove"]')).toBeNull()
    expect(document.body.querySelector('[data-test="choose"]').textContent).toContain('Add picture')
    faceApiUntouched()
    wrapper.unmount()
  })

  it('has no menu for someone who cannot edit', async () => {
    const wrapper = await mountCell(fixture, false)
    expect(wrapper.find('[data-test="photo-menu"]').exists()).toBe(false)
    wrapper.unmount()
  })

  it('resizes a picked picture, uploads it as the viewing picture, and asks the list to reload', async () => {
    const wrapper = await mountCell({ ...fixture, view_photo_sha: '' })
    const file = new File(['x'], 'rama.jpg', { type: 'image/jpeg' })
    await pickFile(wrapper, file)
    await flushPromises()
    expect(resize).toHaveBeenCalledWith(file)
    expect(api.setBranchSalespersonViewPhoto).toHaveBeenCalledWith(fixture.id, expect.any(Blob))
    expect(notify.success).toHaveBeenCalledWith('Picture saved. The till\'s Attendance page shows it.')
    expect(wrapper.emitted('changed')).toHaveLength(1)
    faceApiUntouched()
    wrapper.unmount()
  })

  it('refuses a non-picture without uploading', async () => {
    const wrapper = await mountCell(fixture)
    await pickFile(wrapper, new File(['x'], 'cv.pdf', { type: 'application/pdf' }))
    await flushPromises()
    expect(api.setBranchSalespersonViewPhoto).not.toHaveBeenCalled()
    expect(notify.error).toHaveBeenCalledWith('The photo must be a JPEG or PNG image')
    expect(wrapper.emitted('changed')).toBeUndefined()
    wrapper.unmount()
  })

  it('shows the server error and does not reload when the upload fails', async () => {
    api.setBranchSalespersonViewPhoto.mockRejectedValueOnce(new Error('the photo is too small (under 120 pixels on a side)'))
    const wrapper = await mountCell(fixture)
    await pickFile(wrapper, new File(['x'], 'a.jpg', { type: 'image/jpeg' }))
    await flushPromises()
    expect(notify.error).toHaveBeenCalledWith('the photo is too small (under 120 pixels on a side)')
    expect(wrapper.emitted('changed')).toBeUndefined()
    wrapper.unmount()
  })

  it('removes the viewing picture only', async () => {
    const wrapper = await mountCell(fixture)
    await openMenu(wrapper)
    document.body.querySelector('[data-test="remove"]').click()
    await flushPromises()
    expect(api.deleteBranchSalespersonViewPhoto).toHaveBeenCalledWith(fixture.id)
    expect(wrapper.emitted('changed')).toHaveLength(1)
    faceApiUntouched()
    wrapper.unmount()
  })

  it('reloads when the viewing picture changes, not when the face photo does', async () => {
    const wrapper = await mountCell(fixture)
    await wrapper.setProps({ person: { ...fixture, photo_sha: '1111111111111111' } })
    await flushPromises()
    expect(api.fetchBranchSalespersonViewPhotoUrl).toHaveBeenCalledTimes(1)
    await wrapper.setProps({ person: { ...fixture, view_photo_sha: 'ffffffffffffffff' } })
    await flushPromises()
    expect(api.fetchBranchSalespersonViewPhotoUrl).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })
})
