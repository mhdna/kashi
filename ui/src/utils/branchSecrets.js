// Write-only secrets of Branch settings: kashi never shows them back, and
// only a value the admin typed goes into the update_settings payload.
export const SECRET_KEYS = [
  'akuvox_password',
  'akuvox_panel_password',
  'attendance_approver_password',
  'admin_password',
]

export function emptySecrets () {
  return Object.fromEntries(SECRET_KEYS.map(key => [key, '']))
}

// The secrets to send: none when the branch manages them itself, else the
// typed ones only (blank keeps the till's current value).
export function secretsPayload (form, managedLocally) {
  if (managedLocally) {return {}}
  const out = {}
  for (const key of SECRET_KEYS) {
    if (form?.[key]) {out[key] = form[key]}
  }
  return out
}
