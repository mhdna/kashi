import { describe, expect, it } from 'vitest'
import { emptySecrets, SECRET_KEYS, secretsPayload } from './branchSecrets'

describe('branch secrets', () => {
  it('starts every secret blank, the panel password included', () => {
    expect(emptySecrets()).toEqual({
      akuvox_password: '',
      akuvox_panel_password: '',
      attendance_approver_password: '',
      admin_password: '',
    })
  })

  it('sends the panel password once typed', () => {
    expect(secretsPayload({ ...emptySecrets(), akuvox_panel_password: 'p4nel' }, false))
      .toEqual({ akuvox_panel_password: 'p4nel' })
  })

  it('sends nothing for blank secrets or a branch that manages them', () => {
    expect(secretsPayload(emptySecrets(), false)).toEqual({})
    expect(secretsPayload(undefined, false)).toEqual({})
    const typed = Object.fromEntries(SECRET_KEYS.map(k => [k, `${k}-x`]))
    expect(secretsPayload(typed, true)).toEqual({})
  })

  it('sends exactly the typed ones, for every mix', () => {
    for (let mask = 0; mask < 1 << SECRET_KEYS.length; mask++) {
      const form = emptySecrets()
      const want = {}
      for (const [i, key] of SECRET_KEYS.entries()) {
        if (mask & (1 << i)) {
          form[key] = `v${mask}-${i}`
          want[key] = form[key]
        }
      }
      expect(secretsPayload(form, false)).toEqual(want)
    }
  })
})
