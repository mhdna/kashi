import { API_BASE } from '@/config'
import { feedQuery } from '@/utils/accessLog'
import { authFetch } from './useApi'

// The Access log page's calls (api/attendance_access_log.go).
export function useAccessLog () {
  // One page of the feed: newest first, before opts.next, within the
  // filters. next is null on the last page.
  async function listAccessLogPage (opts) {
    const res = await authFetch(`${API_BASE}/access_log?${feedQuery(opts)}`)
    if (!res.ok) {
      const err = await res.json().catch(() => ({}))
      throw new Error(err.error || `Request failed with status ${res.status}`)
    }
    const body = await res.json()
    return {
      entries: body.entries ?? [],
      tills: body.tills ?? [],
      counts: body.counts ?? { all: 0, staff: 0, visitors: 0, refused: 0 },
      next: body.next ?? null,
    }
  }

  // An object URL the caller revokes when done.
  async function fetchAccessPicture (id) {
    const res = await authFetch(`${API_BASE}/access_log/${id}/picture`)
    if (!res.ok) {
      throw new Error('The picture could not be loaded')
    }
    return URL.createObjectURL(await res.blob())
  }

  return { listAccessLogPage, fetchAccessPicture }
}
