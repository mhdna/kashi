import { expect, it } from 'vitest'
import { FR } from './fr'

it('shows no stray backslash in any French text', () => {
  expect(FR.Overview).toBe('Vue d\'ensemble')
  expect(Object.values(FR).filter(text => String(text).includes('\\'))).toEqual([])
})
