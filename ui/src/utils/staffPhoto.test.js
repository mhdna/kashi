import { describe, expect, it } from 'vitest'
import { fitWithin, STAFF_PHOTO_MAX_SIDE, STAFF_PHOTO_MIN_SIDE, staffPhotoProblem, tooSmall } from './staffPhoto'

describe('fitWithin', () => {
  it('shrinks a phone photo so its longest side is the max, keeping the shape', () => {
    expect(fitWithin(3024, 4032)).toEqual({ width: 600, height: 800 })
    expect(fitWithin(4000, 3000)).toEqual({ width: 800, height: 600 })
  })

  it('keeps a photo that is already small enough', () => {
    expect(fitWithin(640, 480)).toEqual({ width: 640, height: 480 })
    expect(fitWithin(800, 800)).toEqual({ width: 800, height: 800 })
  })

  it('handles empty or broken sizes without NaN', () => {
    expect(fitWithin(0, 100)).toEqual({ width: 0, height: 0 })
    expect(fitWithin(Number.NaN, 100)).toEqual({ width: 0, height: 0 })
    expect(fitWithin(-5, 100)).toEqual({ width: 0, height: 0 })
  })

  it('never exceeds the max, never upsizes, keeps the ratio, over many sizes', () => {
    let seed = 7
    const rand = () => (seed = (seed * 16_807) % 2_147_483_647) / 2_147_483_647
    for (let i = 0; i < 500; i++) {
      const w = 1 + Math.floor(rand() * 9000)
      const h = 1 + Math.floor(rand() * 9000)
      const out = fitWithin(w, h)
      expect(Math.max(out.width, out.height)).toBeLessThanOrEqual(STAFF_PHOTO_MAX_SIDE)
      expect(out.width).toBeLessThanOrEqual(w)
      expect(out.height).toBeLessThanOrEqual(h)
      expect(out.width).toBeGreaterThanOrEqual(1)
      expect(out.height).toBeGreaterThanOrEqual(1)
      if (Math.min(out.width, out.height) > 20) {
        expect(Math.abs(out.width / out.height - w / h) / (w / h)).toBeLessThan(0.05)
      }
    }
  })
})

describe('staffPhotoProblem', () => {
  it('accepts phone and camera photo types', () => {
    for (const type of ['image/jpeg', 'image/png', 'image/webp', 'image/heic', '']) {
      expect(staffPhotoProblem({ type })).toBe('')
    }
  })

  it('refuses no file and non-photos', () => {
    expect(staffPhotoProblem(null)).toBe('Choose a photo')
    expect(staffPhotoProblem({ type: 'application/pdf' })).toBe('The photo must be a JPEG or PNG image')
    expect(staffPhotoProblem({ type: 'image/gif' })).toBe('The photo must be a JPEG or PNG image')
  })
})

describe('tooSmall', () => {
  it('matches the server minimum', () => {
    expect(tooSmall(STAFF_PHOTO_MIN_SIDE, STAFF_PHOTO_MIN_SIDE)).toBe(false)
    expect(tooSmall(STAFF_PHOTO_MIN_SIDE - 1, 500)).toBe(true)
    expect(tooSmall(500, STAFF_PHOTO_MIN_SIDE - 1)).toBe(true)
  })
})
