// What the send dialog says it will attach: the file's name, or with one
// file per register how many files (the email lists each one).
import { t } from '@/i18n'

export function attachmentText (preview) {
  const names = preview?.filenames ?? []
  if (names.length > 1) {
    return t('{count} files, one per register', { count: names.length })
  }
  return names[0] ?? preview?.filename ?? ''
}

export function attachmentTitle (preview) {
  return (preview?.filenames ?? [preview?.filename ?? '']).join('\n')
}
