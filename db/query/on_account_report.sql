-- name: OnAccountReport :many
-- Till sales in [from_at, to_at) with a part still "On Account", one row per
-- sale with that part summed. Settling a sale rewrites its payment lines
-- (createBranchInvoiceSettlement), so what is left is what is still owed.
-- The client is the sale's own (client_uid) or the till's linked client;
-- client_id 0 means the sale has none.
SELECT
  bi.id,
  bi.branch_id,
  b.name::text AS branch_name,
  bi.branch_invoice_code,
  bi.kind,
  bi.occurred_at,
  bi.grand_total,
  SUM(bip.amount)::bigint AS on_account,
  COALESCE(c.id, lc.id, 0)::bigint AS client_id,
  COALESCE(c.name, lc.name, '')::text AS client_name,
  COALESCE(c.phone, lc.phone, '')::text AS client_phone,
  COALESCE(s.name, bi.salesperson_name)::text AS salesperson_name
FROM branch_invoice_payments bip
JOIN branch_invoices bi ON bi.id = bip.branch_invoice_id
JOIN branches b ON b.id = bi.branch_id
LEFT JOIN clients c ON c.uid = bi.client_uid
LEFT JOIN client_links cl ON cl.register_id = bi.register_id AND cl.branch_client_id = bi.branch_client_id
LEFT JOIN clients lc ON lc.id = cl.client_id
LEFT JOIN salespersons s ON s.id = bi.salesperson_id
WHERE lower(trim(bip.account_name)) = 'on account'
  AND bi.cancelled_at IS NULL
  AND bi.occurred_at >= sqlc.arg(from_at) AND bi.occurred_at < sqlc.arg(to_at)
  AND (sqlc.arg(branch_id)::bigint = 0 OR bi.branch_id = sqlc.arg(branch_id))
  AND NOT b.hidden_from_reports
  AND bi.register_id NOT IN (SELECT id FROM branch_registers WHERE hidden_from_reports)
GROUP BY bi.id, b.name, c.id, lc.id, s.name
HAVING SUM(bip.amount) <> 0
ORDER BY bi.occurred_at, bi.id;
