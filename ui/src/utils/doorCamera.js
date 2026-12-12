// The Door camera page's status line, from what GET /door_camera last
// answered (api/door_camera.go). The till relays the Akuvox's stream only
// while someone watches, so the first frame takes a few seconds, and a
// shop's uplink brings about a frame a second, sometimes with gaps.

// How long to wait for the first frame before saying the till may be off.
export const DOOR_CAMERA_PATIENCE_MS = 15_000
// Without a new frame for this long, the picture is shown as paused.
export const DOOR_CAMERA_STALE_MS = 5000

// doorCameraStatus returns { tone: 'ok' | 'muted' | 'error', key, params }.
// last: { kind: 'frame' } or { kind: 'waiting', error }, or null before the
// first answer; lastNewFrameAt: when a new frame last arrived (0 = never);
// startedAt and now are milliseconds.
export function doorCameraStatus (last, startedAt, now, lastNewFrameAt = 0) {
  if (last?.error) {
    return { tone: 'error', key: 'The till could not show the camera: {error}', params: { error: last.error } }
  }
  if (lastNewFrameAt) {
    return now - lastNewFrameAt > DOOR_CAMERA_STALE_MS
      ? { tone: 'muted', key: 'Paused, waiting for the till', params: {} }
      : { tone: 'ok', key: 'Live', params: {} }
  }
  if (now - startedAt < DOOR_CAMERA_PATIENCE_MS) {
    return { tone: 'muted', key: 'Starting the camera through the till', params: {} }
  }
  return { tone: 'error', key: 'No picture yet. Is the till at this branch on, with the attendance machine set up?', params: {} }
}
