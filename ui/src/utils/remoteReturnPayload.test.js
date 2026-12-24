import { describe, expect, it } from 'vitest'
import { remoteReturnItems, remoteReturnPayload } from './remoteReturnPayload'
import { soldLineName } from './soldLine'

// The sale RS/CT/2026/00068 returned from: SA/CT/2026/02923.
const sale = { id: 123_286, client_ref: '46a9e27e-1ad6-48c4-a798-3d95121e3c01' }
const items = [
  { branch_product_id: 11_429, quantity: 1, unit_price: 900 },
  { branch_product_id: 11_684, quantity: 1, unit_price: 1500 },
  { branch_product_id: 7934, quantity: 1, unit_price: 2900 },
]

describe('remoteReturnPayload', () => {
  it('ticked (the default) sends no print_receipt: the till decides', () => {
    expect(remoteReturnPayload({ invoice: sale, reason: '', items })).toEqual({
      branch_invoice_id: 123_286,
      client_ref: sale.client_ref,
      reason: '',
      items,
      replacements: [],
    })
    expect(remoteReturnPayload({ invoice: sale, items, printReceipt: true })).not.toHaveProperty('print_receipt')
  })

  it('unticked tells the till not to print', () => {
    expect(remoteReturnPayload({ invoice: sale, items, printReceipt: false }).print_receipt).toBe(false)
  })

  it('an exchange carries its replacements and the choice', () => {
    const replacements = [{ variant_id: 77, quantity: 2 }]
    const payload = remoteReturnPayload({ invoice: sale, reason: 'size', items: items.slice(0, 1), replacements, printReceipt: false })
    expect(payload).toEqual({
      branch_invoice_id: 123_286,
      client_ref: sale.client_ref,
      reason: 'size',
      items: items.slice(0, 1),
      replacements,
      print_receipt: false,
    })
  })

  it('a cancel sends cancel and no items, with the choice', () => {
    expect(remoteReturnPayload({ invoice: sale, reason: 'mistake', cancel: true, printReceipt: false })).toEqual({
      branch_invoice_id: 123_286,
      client_ref: sale.client_ref,
      reason: 'mistake',
      cancel: true,
      print_receipt: false,
    })
    expect(remoteReturnPayload({ invoice: sale, cancel: true })).not.toHaveProperty('print_receipt')
  })

  it('every combination: print_receipt is there exactly when unticked', () => {
    for (const cancel of [true, false]) {
      for (const printReceipt of [true, false, undefined]) {
        for (const reason of ['', undefined, null, 'x']) {
          const payload = remoteReturnPayload({ invoice: sale, reason, items, cancel, printReceipt })
          expect('print_receipt' in payload).toBe(printReceipt === false)
          expect(payload.reason).toBe(reason || '')
          expect('items' in payload).toBe(!cancel)
          expect(payload.client_ref).toBe(sale.client_ref)
        }
      }
    }
  })
})

describe('remoteReturnPayload payments', () => {
  const payments = [{ account_name: 'Cash $$', amount_cents: -1000 }, { account_name: 'Visa', amount_cents: -1400 }]
  it('carries the split the admin entered', () => {
    expect(remoteReturnPayload({ invoice: sale, items, payments }).payments).toEqual(payments)
  })
  it('sends no payments when there are none: the till settles it', () => {
    expect(remoteReturnPayload({ invoice: sale, items })).not.toHaveProperty('payments')
    expect(remoteReturnPayload({ invoice: sale, items, payments: [] })).not.toHaveProperty('payments')
  })
  it('a cancel never carries payments', () => {
    expect(remoteReturnPayload({ invoice: sale, cancel: true, payments })).not.toHaveProperty('payments')
  })
})

describe('remoteReturnItems', () => {
  const row = (over, item) => ({
    selected: true,
    quantity: 1,
    maxQuantity: 2,
    ...over,
    item: { branch_product_id: 5, unit_price: 3000, discount: 0, sale_option: '', ...item },
  })

  it('tells apart lines sold at one shelf price', () => {
    expect(remoteReturnItems([
      row({}, { discount: 50, sale_option: '50% stand' }),
      row({}, { sale_option: '$10 stand' }),
    ])).toEqual([
      { branch_product_id: 5, unit_price: 3000, discount: 50, sale_option: '50% stand', quantity: 1 },
      { branch_product_id: 5, unit_price: 3000, discount: 0, sale_option: '$10 stand', quantity: 1 },
    ])
  })

  it('names no stand on an older line, which has none to match', () => {
    expect(remoteReturnItems([row()])[0]).not.toHaveProperty('sale_option')
    expect(remoteReturnItems([row({}, { sale_option: undefined })])[0]).not.toHaveProperty('sale_option')
  })

  it('leaves out what is unticked and keeps quantities within the line', () => {
    const quantities = [0, '', 1, 2, 9, 'x'].map(quantity => remoteReturnItems([row({ quantity })])[0].quantity)
    expect(quantities).toEqual([1, 1, 1, 2, 2, 1])
    expect(remoteReturnItems([row({ selected: false })])).toEqual([])
  })
})

describe('soldLineName', () => {
  it('says what the line was sold as', () => {
    expect(soldLineName({ product_name: 'Lady Pants', sale_option: '$10 stand' })).toBe('Lady Pants ($10 stand)')
    expect(soldLineName({ product_name: 'Lady Pants', sale_option: '' })).toBe('Lady Pants')
    expect(soldLineName({ branch_product_id: 12 })).toBe('Unknown product (#12)')
  })
})
