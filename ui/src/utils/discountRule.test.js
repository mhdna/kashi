import { describe, expect, it } from 'vitest'
import { FR } from '@/i18n/fr'
import { choiceRows, choicesPayload, choicesText, typedCents, wholePercent } from './discountRule'

const OPTIONS = [{ id: 1, name: 'Summer' }, { id: 2, name: 'Winter' }, { id: 5, name: '50% stand' }]

describe('choicesPayload', () => {
  it('the shop\'s case: a 50% rail and a $10 rail, the second one new', () => {
    const got = choicesPayload([
      { option: '50% stand', dealId: 0, percent: '50' },
      { option: ' $10 stand ', dealId: 9, percent: '' },
    ], OPTIONS, true)
    expect(got.missing).toEqual(['$10 stand'])
    expect(got.options).toEqual([
      { sale_option_id: 5, sale_option: '50% stand', discount: 50, deal_id: 0 },
      { sale_option_id: 0, sale_option: '$10 stand', discount: 0, deal_id: 9 },
    ])
  })

  it('finds an option whatever its case, and skips a row left empty', () => {
    const got = choicesPayload([{ option: 'summer', dealId: 0, percent: 0 }, { option: null, dealId: 0, percent: '' }], OPTIONS, true)
    expect(got.missing).toEqual([])
    expect(got.options).toEqual([{ sale_option_id: 1, sale_option: 'Summer', discount: 0, deal_id: 0 }])
  })

  it('says what is wrong, in words that have a French version', () => {
    const cases = [
      [[{ option: '', dealId: 0, percent: '20' }], 'Give every choice a name, like "$10 stand".'],
      [[{ option: 'Winter', dealId: 0, percent: '5' }, { option: 'winter', dealId: 9, percent: '' }], '{name} is there twice.'],
      [[{ option: 'Winter', dealId: 0, percent: '' }], 'Enter a {name} discount from 0 to 100.'],
      [[{ option: 'Winter', dealId: 0, percent: '101' }], 'Enter a {name} discount from 0 to 100.'],
      [[], 'Add the choices the cashier picks from.'],
    ]
    for (const [rows, error] of cases) {
      expect(choicesPayload(rows, OPTIONS, true).error).toBe(error)
      expect(FR[error]).toBeTruthy()
    }
    expect(choicesPayload([], OPTIONS, false)).toEqual({ options: [], missing: [] })
  })

  it('a saved rule opened and closed again is unchanged, for any mix', () => {
    for (let n = 0; n < 300; n++) {
      const options = OPTIONS.filter(() => Math.random() < 0.7).map(o => {
        const deal = Math.random() < 0.5
        return { sale_option_id: o.id, sale_option: o.name, discount: deal ? 0 : Math.floor(Math.random() * 101), deal_id: deal ? 9 : 0 }
      })
      expect(choicesPayload(choiceRows({ options }), OPTIONS, false)).toEqual({ options, missing: [] })
    }
  })
})

it('typed numbers', () => {
  expect(['25', '0.1', '', null, '-1', 'x'].map(v => typedCents(v))).toEqual([2500, 10, 0, 0, null, null])
  expect(['0', '100', '', '1.5', '101', '-1', null].map(v => wholePercent(v))).toEqual([0, 100, null, null, null, null, null])
})

it('says what each stand gives', () => {
  const options = [{ sale_option: '50% stand', discount: 50, deal_id: 0 }, { sale_option: '$10 stand', discount: 0, deal_id: 9 }]
  expect(choicesText(options, () => '$10 each')).toBe('50% stand: 50%, $10 stand: $10 each')
})
