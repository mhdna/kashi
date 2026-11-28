# Exchange a sale made on another till (work in progress)

Agreed 2026-11-28: cashier picks branch + register (default this one), types the number;
the till fetches that sale from central (online only); refund and stock count at this till;
the original seller still loses the sale; the ORIGINAL till's exchange window applies; any
cashier can, with a till display pref to turn it off.

## Done on branch `cross-branch-exchange` (kashi)

- `db/query/exchange_elsewhere.sql`: ListExchangeRegisters, GetExchangeElsewhereSale (window =
  the register's reported `exchange_window_hours`, else branch setting), GetBranchSaleByClientRef,
  ListReturnedOfSaleElsewhere (returned qty per product/price/discount, other registers, not cancelled).
- Migration 000263: indexes on `branch_invoices(client_ref)` and `(related_client_ref)`.

## Still to do (kashi)

- `GET /branch/exchange_registers`, `GET /branch/exchange_sale?register=&code=` handlers + tests.
- On a pushed return/exchange whose sale is on another register: enqueue `sale_returned_elsewhere`
  to the sale's register with ListReturnedOfSaleElsewhere(exclude = sale's register).
- Drop `o.branch_id = bi.branch_id` in the 6 return-to-sale salesperson joins (reports.sql x4,
  branch_day_summary.sql, salesperson_performance.sql). Referral cancel-on-return stays per branch.

## Decided 2026-11-28: the till keeps the other till's sale in its own tables (A)

Audit: ~50 till queries read `invoices` / `sales_invoices` (shift totals, income, stats, targets,
invoice list, sync backfill, client profile, referrals, salesperson ids). A copy inserted there
would be counted as this till's sale unless every one is filtered, and every future query too.

- **A (recommended): own tables** `foreign_sales` + `foreign_sale_lines`, never in `invoices`.
  Every report stays right by construction. Cost: exchange code (lookup, quote, checkout,
  returned-qty, sync related ref, receipt, invoice detail) learns a second source, and
  `return_invoices.sales_invoice_id` needs a rebuild to allow a foreign sale instead.
- B: copy into `invoices` + `sales_invoices` with a flag; exchange code unchanged, but ~50 queries
  need `AND NOT foreign` and any query missing it silently double counts.

## Not in v1

- Sales with deal lines (B1G1 etc.): central has no deal terms/uids or earlier deal adjustments,
  so they can't be credited correctly; the till says to exchange them where they were bought.
