// Staff face photos for the attendance machine. The browser shrinks the
// picture before upload: phone photos are several MB, the machine only needs
// a clear face, and kashi keeps the photo in its database.

// Longest side after resizing. Big enough for face recognition, small enough
// to stay well under the server's limit.
export const STAFF_PHOTO_MAX_SIDE = 800
// The server refuses anything smaller (api/salesperson_photo.go).
export const STAFF_PHOTO_MIN_SIDE = 120

const ACCEPTED_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp', 'image/heic', 'image/heif'])

// fitWithin scales width x height down so the longest side is at most max,
// keeping the shape. Pictures already small enough keep their size.
export function fitWithin (width, height, max = STAFF_PHOTO_MAX_SIDE) {
  if (!(width > 0) || !(height > 0)) {
    return { width: 0, height: 0 }
  }
  const scale = Math.min(1, max / Math.max(width, height))
  return {
    width: Math.max(1, Math.round(width * scale)),
    height: Math.max(1, Math.round(height * scale)),
  }
}

// staffPhotoProblem says why a picked file can't be used, or '' when it can.
// The size check runs on the decoded picture (see resizeStaffPhoto).
export function staffPhotoProblem (file) {
  if (!file) {
    return 'Choose a photo'
  }
  if (file.type && !ACCEPTED_TYPES.has(file.type)) {
    return 'The photo must be a JPEG or PNG image'
  }
  return ''
}

export function tooSmall (width, height) {
  return width < STAFF_PHOTO_MIN_SIDE || height < STAFF_PHOTO_MIN_SIDE
}

// resizeStaffPhoto turns a picked file into a JPEG blob no larger than
// STAFF_PHOTO_MAX_SIDE. createImageBitmap applies the phone's rotation
// (EXIF), so the face is upright on the machine.
export async function resizeStaffPhoto (file) {
  const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
  try {
    if (tooSmall(bitmap.width, bitmap.height)) {
      throw new Error('The photo is too small')
    }
    const { width, height } = fitWithin(bitmap.width, bitmap.height)
    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    canvas.getContext('2d').drawImage(bitmap, 0, 0, width, height)
    const blob = await new Promise(resolve => canvas.toBlob(resolve, 'image/jpeg', 0.9))
    if (!blob) {
      throw new Error('The photo could not be read')
    }
    return blob
  } finally {
    bitmap.close?.()
  }
}
