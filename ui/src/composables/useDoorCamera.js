import { API_BASE } from '@/config'
import { authFetch } from './useApi'

// The Door camera page's call (api/door_camera.go).
export function useDoorCamera () {
  // { kind: 'frame', url, at } (the caller revokes url) or
  // { kind: 'waiting', error }.
  async function fetchDoorFrame (branchId) {
    const res = await authFetch(`${API_BASE}/door_camera?branch_id=${encodeURIComponent(branchId)}`)
    if (res.status === 200) {
      const at = Date.parse(res.headers.get('X-Frame-At') || '') || Date.now()
      return { kind: 'frame', url: URL.createObjectURL(await res.blob()), at }
    }
    const body = await res.json().catch(() => ({}))
    if (res.status === 202) {
      return { kind: 'waiting', error: body.error || '' }
    }
    throw new Error(body.error || `Request failed with status ${res.status}`)
  }
  return { fetchDoorFrame }
}
