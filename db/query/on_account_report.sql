-- name: OnAccountReport :many
-- Till sales in [from_at, to_at) with a part still "On Account", one row per
-- sale with that part summed. Settling a sale rewrites its payment lines
-- (createBranchInvoiceSettlement), so what is left is what is still owed.
-- A return of the sale refunds its On Account part as a negative On Account
-- line on the return (kashi-pos settleRefundOnAccount); that line is netted
-- into the sale's row, whenever the return happened, so a returned sale drops
-- out instead of showing next to its return.
-- The client is the sale's own (client_uid) or the till's linked client;
-- client_id 0 means the sale has none.
WITH owed AS (
  SELECT COALESCE(orig.id, inv.id) AS sale_id, SUM(bip.amount)::bigint AS amount
  FROM branch_invoice_payments bip
  JOIN branch_invoices inv ON inv.id = bip.branch_invoice_id
  LEFT JOIN branch_invoices orig ON inv.kind = 'return' AND orig.branch_id = inv.branch_id
    AND orig.client_ref = inv.related_client_ref AND orig.cancelled_at IS NULL
  WHERE lower(trim(bip.account_name)) = 'on account'
    AND inv.cancelled_at IS NULL
  GROUP BY 1
)
SELECT
  bi.id,
  bi.branch_id,
  b.name::text AS branch_name,
  bi.branch_invoice_code,
  bi.kind,
  bi.occurred_at,
  bi.grand_total,
  o.amount AS on_account,
  COALESCE(c.id, lc.id, 0)::bigint AS client_id,
  COALESCE(c.name, lc.name, '')::text AS client_name,
  COALESCE(c.phone, lc.phone, '')::text AS client_phone,
  COALESCE(s.name, bi.salesperson_name)::text AS salesperson_name
FROM owed o
JOIN branch_invoices bi ON bi.id = o.sale_id
JOIN branches b ON b.id = bi.branch_id
LEFT JOIN clients c ON c.uid = bi.client_uid
LEFT JOIN client_links cl ON cl.register_id = bi.register_id AND cl.branch_client_id = bi.branch_client_id
LEFT JOIN clients lc ON lc.id = cl.client_id
LEFT JOIN salespersons s ON s.id = bi.salesperson_id
WHERE o.amount <> 0
  AND bi.occurred_at >= sqlc.arg(from_at) AND bi.occurred_at < sqlc.arg(to_at)
  AND (sqlc.arg(branch_id)::bigint = 0 OR bi.branch_id = sqlc.arg(branch_id))
  AND NOT b.hidden_from_reports
  AND bi.register_id NOT IN (SELECT id FROM branch_registers WHERE hidden_from_reports)
ORDER BY bi.occurred_at, bi.id;
