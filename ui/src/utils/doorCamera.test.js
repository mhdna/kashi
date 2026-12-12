import { describe, expect, it } from 'vitest'
import { DOOR_CAMERA_PATIENCE_MS, DOOR_CAMERA_STALE_MS, doorCameraStatus } from './doorCamera'

describe('doorCameraStatus', () => {
  const start = 1_000_000
  it('starts, then goes live', () => {
    expect(doorCameraStatus(null, start, start).key).toBe('Starting the camera through the till')
    expect(doorCameraStatus({ kind: 'waiting' }, start, start + 3000).tone).toBe('muted')
    expect(doorCameraStatus({ kind: 'frame', at: start + 4000 }, start, start + 4000)).toEqual({ tone: 'ok', key: 'Live', params: {} })
  })
  it('says the till may be off after waiting too long', () => {
    expect(doorCameraStatus({ kind: 'waiting' }, start, start + DOOR_CAMERA_PATIENCE_MS + 1).tone).toBe('error')
  })
  it('shows the till error', () => {
    expect(doorCameraStatus({ kind: 'waiting', error: 'unreachable' }, start, start + 100)).toEqual({ tone: 'error', key: 'The till could not show the camera: {error}', params: { error: 'unreachable' } })
  })
  it('pauses when frames stop coming', () => {
    const lastFrame = start + 10_000
    expect(doorCameraStatus({ kind: 'waiting' }, start, lastFrame + DOOR_CAMERA_STALE_MS + 1, lastFrame).key).toBe('Paused, waiting for the till')
    expect(doorCameraStatus({ kind: 'waiting' }, start, lastFrame + 1000, lastFrame).key).not.toBe('Paused, waiting for the till')
  })
})
