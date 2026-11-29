export function formatMoney (cents) {
  return (Number(cents) / 100).toFixed(2)
}

// The default currency is stored in its smallest unit (USC, US cents -- see
// db/migrations/000013), but formatMoney has already turned the amount into
// dollars, so label it USD rather than USC.
export function displayCurrencyCode (code) {
  return code === 'USC' ? 'USD' : (code ?? '')
}

// "$9,603.19", whatever the browser's language: a French one would otherwise
// write dollars as "9 603,19 $US".
export function formatUSD (cents, options = {}) {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency: 'USD', ...options }).format((Number(cents) || 0) / 100)
}

// Compact money for at-a-glance panels: $840, $12.4K, $1.2M. Negative
// amounts keep the sign outside the symbol: -$1.2K.
export function formatCompactMoney (cents) {
  const n = Number(cents || 0) / 100
  const abs = Math.abs(n)
  const sign = n < 0 ? '-' : ''
  if (abs >= 1e6) {
    return `${sign}$${(abs / 1e6).toFixed(1)}M`
  }
  if (abs >= 1e3) {
    return `${sign}$${(abs / 1e3).toFixed(1)}K`
  }
  return `${sign}$${abs.toFixed(0)}`
}

// An amount for reading, with its sign outside the symbol: "$28", "−$5".
// Invoices carry no currency code (their totals are USD), so no code means
// dollars; any other currency keeps its code after the number:
// "200,000 LBP".
export function formatAmount (amount, currency = '') {
  const value = Number(amount || 0) / 100
  const formatted = new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 }).format(Math.abs(value))
  const sign = amount < 0 ? '−' : ''
  if (!currency || currency === 'USD') {return `${sign}$${formatted}`}
  return `${sign}${formatted} ${currency}`
}

// A whole-LBP amount, as the tills report shift floats and counts (no
// hundredths, unlike formatAmount's input): "7,900,000 LBP", "−2,400,000 LBP".
export function formatLBP (units) {
  const n = Number(units || 0)
  const sign = n < 0 ? '−' : ''
  return `${sign}${new Intl.NumberFormat(undefined, { maximumFractionDigits: 0 }).format(Math.abs(n))} LBP`
}
