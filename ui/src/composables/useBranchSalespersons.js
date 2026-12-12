import { API_BASE } from '@/config'
import { authFetch } from './useApi'

// Same shape as useBranchTargets.js: list/create are nested under a branch
// id (/branches/:id/salespersons), while update/deactivate address the
// salesperson directly (/salespersons/:id[/active]).

async function requestJSON (url, options) {
  const res = await authFetch(url, options)
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error(err.error || `Request failed with status ${res.status}`)
  }
  if (res.status === 204) {
    return null
  }
  return res.json().catch(() => null)
}

export function useBranchSalespersons () {
  async function listBranchSalespersons (branchId) {
    const data = await requestJSON(`${API_BASE}/branches/${branchId}/salespersons`)
    return data?.salespersons ?? []
  }

  async function createBranchSalesperson (branchId, name, attendanceUserId = '', isSalesperson = true) {
    return requestJSON(`${API_BASE}/branches/${branchId}/salespersons`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, attendance_user_id: attendanceUserId, is_salesperson: isSalesperson }),
    })
  }

  // Whether the branch's tills offer this person at checkout. Off for staff
  // who only punch attendance.
  async function setBranchSalespersonIsSalesperson (id, isSalesperson) {
    return requestJSON(`${API_BASE}/salespersons/${id}/is_salesperson`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ is_salesperson: isSalesperson }),
    })
  }

  // The salesperson's user number on the branch's fingerprint device. Once
  // set here kashi decides it, and the branch's tills take this value.
  async function setBranchSalespersonAttendanceId (id, attendanceUserId) {
    return requestJSON(`${API_BASE}/salespersons/${id}/attendance_id`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ attendance_user_id: attendanceUserId }),
    })
  }

  async function updateBranchSalesperson (id, name) {
    return requestJSON(`${API_BASE}/salespersons/${id}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name }),
    })
  }

  async function setBranchSalespersonActive (id, isActive) {
    return requestJSON(`${API_BASE}/salespersons/${id}/active`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ is_active: isActive }),
    })
  }

  async function setBranchSalespersonColor (id, color) {
    return requestJSON(`${API_BASE}/salespersons/${id}/color`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ color }),
    })
  }

  // The face photo the branch's till sends to its attendance machine.
  async function setBranchSalespersonPhoto (id, blob) {
    const form = new FormData()
    form.append('photo', blob, 'face.jpg')
    return requestJSON(`${API_BASE}/salespersons/${id}/photo`, { method: 'PUT', body: form })
  }

  async function deleteBranchSalespersonPhoto (id) {
    return requestJSON(`${API_BASE}/salespersons/${id}/photo`, { method: 'DELETE' })
  }

  async function fetchBranchSalespersonPhotoUrl (id) {
    const res = await authFetch(`${API_BASE}/salespersons/${id}/photo`, { cache: 'no-cache' })
    if (!res.ok) {
      throw new Error('The photo could not be loaded')
    }
    return URL.createObjectURL(await res.blob())
  }

  // The viewing picture: the avatar the till's Attendance page shows. Never
  // sent to the attendance machine (that's the face photo above).
  async function setBranchSalespersonViewPhoto (id, blob) {
    const form = new FormData()
    form.append('photo', blob, 'avatar.jpg')
    return requestJSON(`${API_BASE}/salespersons/${id}/view_photo`, { method: 'PUT', body: form })
  }

  async function deleteBranchSalespersonViewPhoto (id) {
    return requestJSON(`${API_BASE}/salespersons/${id}/view_photo`, { method: 'DELETE' })
  }

  async function fetchBranchSalespersonViewPhotoUrl (id) {
    const res = await authFetch(`${API_BASE}/salespersons/${id}/view_photo`, { cache: 'no-cache' })
    if (!res.ok) {
      throw new Error('The photo could not be loaded')
    }
    return URL.createObjectURL(await res.blob())
  }

  return {
    listBranchSalespersons,
    setBranchSalespersonViewPhoto,
    deleteBranchSalespersonViewPhoto,
    fetchBranchSalespersonViewPhotoUrl,
    setBranchSalespersonPhoto,
    deleteBranchSalespersonPhoto,
    fetchBranchSalespersonPhotoUrl,
    setBranchSalespersonColor,
    createBranchSalesperson,
    setBranchSalespersonAttendanceId,
    setBranchSalespersonIsSalesperson,
    updateBranchSalesperson,
    setBranchSalespersonActive,
  }
}
