import { API_BASE } from '@/config'
import { authFetch } from './useApi'

// The Access log page's calls (api/attendance_access_log.go).
export function useAccessLog () {
  async function listAccessLog (branchId, day) {
    const res = await authFetch(`${API_BASE}/access_log?branch_id=${encodeURIComponent(branchId)}&day=${encodeURIComponent(day)}`)
    if (!res.ok) {
      const err = await res.json().catch(() => ({}))
      throw new Error(err.error || `Request failed with status ${res.status}`)
    }
    const body = await res.json()
    return { entries: body.entries ?? [], tills: body.tills ?? [] }
  }

  // An object URL the caller revokes when done.
  async function fetchAccessPicture (id) {
    const res = await authFetch(`${API_BASE}/access_log/${id}/picture`)
    if (!res.ok) {
      throw new Error('The picture could not be loaded')
    }
    return URL.createObjectURL(await res.blob())
  }

  return { listAccessLog, fetchAccessPicture }
}
