// The remote_return_invoice command body kashi sends a till (kashi-pos
// commands.go remoteReturnInvoiceCommandPayload).
//
// printReceipt is the dialog's "Print the receipt on the till": unticked
// sends print_receipt: false and the till never prints it; ticked sends
// nothing, so the till prints by its own "Print return receipts" setting
// (and a till from before the setting prints as it always has).
//
// payments, when the admin split the refund (or an exchange's difference)
// between payment methods, go as entered: [{ account_name, amount_cents,
// amount_units? }]. None: the till settles it on its own. A cancel takes none.
export function remoteReturnPayload ({ invoice, reason = '', items, replacements, cancel = false, printReceipt = true, payments = [] }) {
  const payload = {
    branch_invoice_id: invoice.id,
    client_ref: invoice.client_ref,
    reason: reason || '',
  }
  if (cancel) {
    payload.cancel = true
  } else {
    payload.items = items ?? []
    payload.replacements = replacements ?? []
    if (payments?.length) {
      payload.payments = payments
    }
  }
  if (printReceipt === false) {
    payload.print_receipt = false
  }
  return payload
}

// The lines to return, from the dialog's rows. A product can sit on several
// lines of one sale (a deal's paid and free units, two prices, two stands);
// the price, percent and what it was sold as tell the till which.
export function remoteReturnItems (rows) {
  return rows
    .filter(row => row.selected)
    .map(({ item, quantity, maxQuantity }) => ({
      branch_product_id: item.branch_product_id,
      unit_price: item.unit_price,
      discount: item.discount,
      ...(item.sale_option ? { sale_option: item.sale_option } : {}),
      quantity: Math.min(Math.max(1, Number(quantity) || 1), maxQuantity),
    }))
}

export const REMOTE_RETURN_RECEIPT_LABEL = 'Print the receipt on the till'
export const REMOTE_RETURN_RECEIPT_HINT = "Unticked, the till doesn't print it. Ticked, it prints if the till prints return receipts. It can be printed later with Print on till."
