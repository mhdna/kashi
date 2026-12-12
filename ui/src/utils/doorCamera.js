// The Door camera page's status line, from what GET /door_camera last
// answered (api/door_camera.go). The till relays the Akuvox's stream only
// while someone watches, so the first frame takes a few seconds.

// How long to wait for the first frame before saying the till may be off.
export const DOOR_CAMERA_PATIENCE_MS = 15_000
// A live picture older than this is shown as paused.
export const DOOR_CAMERA_STALE_MS = 4000

// doorCameraStatus returns { tone: 'ok' | 'muted' | 'error', key, params }.
// last: { kind: 'frame', at } or { kind: 'waiting', error }, or null before
// the first answer; startedAt and now are milliseconds.
export function doorCameraStatus (last, startedAt, now, lastFrameAt = 0) {
  if (last?.kind === 'frame') {
    return { tone: 'ok', key: 'Live', params: {} }
  }
  if (last?.error) {
    return { tone: 'error', key: 'The till could not show the camera: {error}', params: { error: last.error } }
  }
  if (lastFrameAt && now - lastFrameAt > DOOR_CAMERA_STALE_MS) {
    return { tone: 'muted', key: 'Paused, waiting for the till', params: {} }
  }
  if (now - startedAt < DOOR_CAMERA_PATIENCE_MS) {
    return { tone: 'muted', key: 'Starting the camera through the till', params: {} }
  }
  return { tone: 'error', key: 'No picture yet. Is the till at this branch on, with the attendance machine set up?', params: {} }
}
