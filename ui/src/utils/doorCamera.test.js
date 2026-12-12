import { describe, expect, it } from 'vitest'
import { DOOR_CAMERA_PATIENCE_MS, DOOR_CAMERA_STALE_MS, doorCameraStatus } from './doorCamera'

describe('doorCameraStatus', () => {
  const start = 1_000_000
  it('starts, then goes live', () => {
    expect(doorCameraStatus(null, start, start).key).toBe('Starting the camera through the till')
    expect(doorCameraStatus({ kind: 'waiting' }, start, start + 3000).tone).toBe('muted')
    expect(doorCameraStatus({ kind: 'frame' }, start, start + 4000, start + 4000)).toEqual({ tone: 'ok', key: 'Live', params: {} })
  })
  it('says the till may be off only when no frame ever came', () => {
    expect(doorCameraStatus({ kind: 'waiting' }, start, start + DOOR_CAMERA_PATIENCE_MS + 1).tone).toBe('error')
  })
  // Centro, 2026-12-12: frames came about once a second, with gaps; the page
  // flipped to the red "No picture yet" between them.
  it('stays live between frames long after the page opened', () => {
    const lastNew = start + 60_000
    for (const gap of [0, 500, 1500, 3000, DOOR_CAMERA_STALE_MS]) {
      for (const last of [{ kind: 'frame' }, { kind: 'waiting' }]) {
        expect(doorCameraStatus(last, start, lastNew + gap, lastNew).key).toBe('Live')
      }
    }
  })
  it('pauses, never red, when frames stop for a while', () => {
    const lastNew = start + 60_000
    const s = doorCameraStatus({ kind: 'waiting' }, start, lastNew + DOOR_CAMERA_STALE_MS + 1, lastNew)
    expect(s).toEqual({ tone: 'muted', key: 'Paused, waiting for the till', params: {} })
    expect(doorCameraStatus({ kind: 'frame' }, start, lastNew + 60_000, lastNew).tone).toBe('muted')
  })
  it('shows the till error', () => {
    expect(doorCameraStatus({ kind: 'waiting', error: 'unreachable' }, start, start + 100)).toEqual({ tone: 'error', key: 'The till could not show the camera: {error}', params: { error: 'unreachable' } })
  })
})
