import { describe, expect, it } from 'vitest'
import { clampPan, MAX_ZOOM, pan, percent, resetView, toggle, wheel, zoomIn, zoomOut, zoomTo } from './pictureZoom'

const W = 800
const H = 600

describe('picture zoom', () => {
  it('starts fitted and cannot zoom out past it', () => {
    expect(resetView()).toEqual({ scale: 1, x: 0, y: 0 })
    expect(zoomOut(resetView(), W, H)).toEqual({ scale: 1, x: 0, y: 0 })
    expect(percent(resetView())).toBe('100%')
  })

  it('zooms in by steps up to the maximum', () => {
    let v = resetView()
    v = zoomIn(v, W, H)
    expect(v.scale).toBe(1.25)
    expect(percent(v)).toBe('125%')
    for (let i = 0; i < 50; i++) {v = zoomIn(v, W, H)}
    expect(v.scale).toBe(MAX_ZOOM)
    expect(zoomOut(zoomIn(resetView(), W, H), W, H).scale).toBeCloseTo(1)
  })

  it('keeps the point under the pointer still', () => {
    const px = 200
    const py = -100
    const v = zoomTo(resetView(), 2, W, H, px, py)
    // The picture point under (px, py) before was (px, py); after, it maps to
    // x + px_img * scale, which must equal px.
    expect(v.x + px * v.scale).toBeCloseTo(px * 2 - px)
    expect(v).toEqual({ scale: 2, x: -200, y: 100 })
  })

  it('never pans the picture off the frame', () => {
    const v = zoomTo(resetView(), 2, W, H)
    expect(pan(v, 10_000, -10_000, W, H)).toEqual({ scale: 2, x: 400, y: -300 })
    expect(pan(resetView(), 50, 50, W, H)).toEqual({ scale: 1, x: 0, y: 0 })
    expect(clampPan({ scale: 1, x: 30, y: -30 }, W, H)).toEqual({ scale: 1, x: 0, y: 0 })
  })

  it('zooming back out recentres the picture', () => {
    let v = zoomTo(resetView(), 4, W, H, 300, 200)
    v = zoomTo(v, 1, W, H, 300, 200)
    expect(v).toEqual({ scale: 1, x: 0, y: 0 })
  })

  it('the wheel zooms in up and out down', () => {
    expect(wheel(resetView(), -100, W, H, 0, 0).scale).toBe(1.25)
    expect(wheel({ scale: 2, x: 0, y: 0 }, 100, W, H, 0, 0).scale).toBe(1.6)
    expect(wheel({ scale: 2, x: 5, y: 5 }, 0, W, H, 0, 0)).toEqual({ scale: 2, x: 5, y: 5 })
  })

  it('double click zooms on the point, and again fits', () => {
    const v = toggle(resetView(), W, H, 100, 0)
    expect(v.scale).toBe(2.5)
    expect(toggle(v, W, H, 0, 0)).toEqual(resetView())
  })

  it('random zooms and pans always stay in bounds', () => {
    let v = resetView()
    let seed = 3
    const rnd = () => { seed = (seed * 16_807) % 2_147_483_647; return seed / 2_147_483_647 }
    for (let i = 0; i < 500; i++) {
      const r = rnd()
      const px = (rnd() - 0.5) * W
      const py = (rnd() - 0.5) * H
      if (r < 0.3) {v = wheel(v, rnd() < 0.5 ? -1 : 1, W, H, px, py)} else if (r < 0.9) {v = pan(v, (rnd() - 0.5) * 900, (rnd() - 0.5) * 900, W, H)} else {v = toggle(v, W, H, px, py)}
      expect(v.scale).toBeGreaterThanOrEqual(1)
      expect(v.scale).toBeLessThanOrEqual(MAX_ZOOM)
      expect(Math.abs(v.x)).toBeLessThanOrEqual(((v.scale - 1) * W) / 2 + 1e-9)
      expect(Math.abs(v.y)).toBeLessThanOrEqual(((v.scale - 1) * H) / 2 + 1e-9)
    }
  })
})
