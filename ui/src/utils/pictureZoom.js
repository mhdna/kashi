// Zoom and pan for the Access log's picture viewer. A view is
// { scale, x, y }: the picture is scaled around its centre, then moved by
// (x, y) pixels. Plain functions so the maths is tested without a browser.

export const MIN_ZOOM = 1
export const MAX_ZOOM = 8
export const ZOOM_STEP = 1.25

export function resetView () {
  return { scale: 1, x: 0, y: 0 }
}

function clamp (n, lo, hi) {
  return Math.min(hi, Math.max(lo, n))
}

// clampPan keeps the picture covering the frame: it never moves further
// than its overflow, and sits centred when not zoomed.
export function clampPan (view, width, height) {
  const maxX = ((view.scale - 1) * width) / 2
  const maxY = ((view.scale - 1) * height) / 2
  return { scale: view.scale, x: clamp(view.x, -maxX, maxX) || 0, y: clamp(view.y, -maxY, maxY) || 0 }
}

// zoomTo sets the scale, keeping the point (px, py) under the pointer
// still. px, py are relative to the frame's centre; without them the zoom
// is around the centre of what is shown.
export function zoomTo (view, scale, width, height, px = 0, py = 0) {
  const next = clamp(scale, MIN_ZOOM, MAX_ZOOM)
  const ratio = next / view.scale
  return clampPan({ scale: next, x: px - (px - view.x) * ratio, y: py - (py - view.y) * ratio }, width, height)
}

export function zoomIn (view, width, height, px = 0, py = 0) {
  return zoomTo(view, view.scale * ZOOM_STEP, width, height, px, py)
}

export function zoomOut (view, width, height, px = 0, py = 0) {
  return zoomTo(view, view.scale / ZOOM_STEP, width, height, px, py)
}

// wheel zooms in on a wheel turned up, out on one turned down.
export function wheel (view, deltaY, width, height, px, py) {
  if (deltaY === 0) {return view}
  return deltaY < 0 ? zoomIn(view, width, height, px, py) : zoomOut(view, width, height, px, py)
}

export function pan (view, dx, dy, width, height) {
  return clampPan({ scale: view.scale, x: view.x + dx, y: view.y + dy }, width, height)
}

// toggle is the double click: fit when zoomed, 2.5 times on the point otherwise.
export function toggle (view, width, height, px, py) {
  return view.scale > 1 ? resetView() : zoomTo(view, 2.5, width, height, px, py)
}

export function percent (view) {
  return `${Math.round(view.scale * 100)}%`
}
