// What a discount list rule gives when a line is sold as an option, e.g. the
// stand it came from: "50% stand: 50%", "$10 stand: a deal of 1 for $10"
// (api/discount_rules.go, migration 000271). Kept apart from the dialog
// (DiscountListRules.vue) so it can be tested on its own.

const blank = value => value == null || String(value).trim() === ''

export function wholePercent (value) {
  if (blank(value)) {return null}
  const n = Number(value)
  return Number.isInteger(n) && n >= 0 && n <= 100 ? n : null
}

// A price typed in dollars as cents: 0 when empty, null when it isn't one.
export function typedCents (value) {
  if (blank(value)) {return 0}
  const n = Number(value)
  return Number.isFinite(n) && n >= 0 ? Math.round(n * 100) : null
}

// The dialog's rows for a saved rule. option is the option's name, dealId 0 a
// percent.
export function choiceRows (rule) {
  return (rule.options ?? []).map(o => ({
    option: o.sale_option,
    dealId: o.deal_id ?? 0,
    percent: o.deal_id ? '' : String(o.discount),
  }))
}

// The rows as the API takes them, with the names of options that don't exist
// yet. { error } holds an English message for t() and its values.
export function choicesPayload (rows, saleOptions, asks) {
  const options = []
  const missing = []
  const seen = new Set()
  for (const row of rows) {
    const name = String(row.option ?? '').trim()
    if (name === '') {
      if (blank(row.percent) && !row.dealId) {continue} // a row added and left empty
      return { error: 'Give every choice a name, like "$10 stand".', values: {} }
    }
    if (seen.has(name.toLowerCase())) {return { error: '{name} is there twice.', values: { name } }}
    seen.add(name.toLowerCase())
    const discount = row.dealId ? 0 : wholePercent(row.percent)
    if (discount === null) {return { error: 'Enter a {name} discount from 0 to 100.', values: { name } }}
    const known = saleOptions.find(o => o.name.toLowerCase() === name.toLowerCase())
    if (!known) {missing.push(name)}
    options.push({ sale_option_id: known?.id ?? 0, sale_option: known?.name ?? name, discount, deal_id: row.dealId || 0 })
  }
  if (asks && options.length === 0) {return { error: 'Add the choices the cashier picks from.', values: {} }}
  return { options, missing }
}

// "50% stand 50%, $10 stand $10 each": what each option gives.
export function choicesText (options, dealName) {
  return (options ?? []).map(o => `${o.sale_option}: ${o.deal_id ? dealName(o.deal_id) : `${o.discount}%`}`).join(', ')
}
