// A till's sold line by name, with what it was sold as (its season, or the
// stand it came from) the way the receipt prints it: "Lady Pants ($10 stand)".
// The name is blank when the line never matched a product here.
export function soldLineName (item) {
  const name = item?.product_name || `Unknown product (#${item?.branch_product_id})`
  return item?.sale_option ? `${name} (${item.sale_option})` : name
}
