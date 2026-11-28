-- Exchanging a sale on another till (kashi-pos exchange_elsewhere.go): the
-- till asks for a sale another register made, by that register's code and
-- the sale's full code, and central answers from what that register pushed.

-- name: ListExchangeRegisters :many
-- Every active register of every active branch, for the till's "where was it
-- bought" picker.
SELECT b.id AS branch_id, b.name AS branch_name, b.code AS branch_code,
       r.id AS register_id, r.code AS register_code, r.name AS register_name
FROM branch_registers r
JOIN branches b ON b.id = r.branch_id
WHERE r.is_active AND b.is_active
ORDER BY b.name, b.id, r.code, r.id;

-- name: GetExchangeElsewhereSale :one
-- The sale, with the exchange window of the till that made it (what it last
-- reported, else its branch's setting): a customer gets the rule of the shop
-- they bought from, wherever they bring it back.
SELECT bi.*, b.name AS branch_name, r.code AS register_code,
       COALESCE((r.reported_settings->>'exchange_window_hours')::bigint,
                bs.exchange_window_hours, 0)::bigint AS exchange_window_hours
FROM branch_invoices bi
JOIN branch_registers r ON r.id = bi.register_id
JOIN branches b ON b.id = bi.branch_id
LEFT JOIN branch_settings bs ON bs.branch_id = bi.branch_id
WHERE upper(r.code) = upper(sqlc.arg(register_code)::text)
  AND upper(bi.branch_invoice_code) = upper(sqlc.arg(invoice_code)::text)
  AND bi.kind = 'sales'
ORDER BY bi.id DESC
LIMIT 1;

-- name: GetBranchSaleByClientRef :one
-- A sale by its client_ref alone: refs are UUIDs, unique across every
-- register, so a return pushed by one till can name a sale of another.
SELECT * FROM branch_invoices
WHERE client_ref = $1 AND kind = 'sales'
ORDER BY id
LIMIT 1;

-- name: ListReturnedOfSaleElsewhere :many
-- What returns and exchanges on registers other than exclude_register_id took
-- back from a sale, per sold line (product, price, percent off), as positive
-- quantities. Cancelled ones gave nothing back.
SELECT bii.product_uid,
       COALESCE(pv.barcode, '')::text AS barcode,
       bii.unit_price,
       bii.discount,
       (-SUM(bii.quantity))::bigint AS quantity
FROM branch_invoices r
JOIN branch_invoice_items bii ON bii.branch_invoice_id = r.id
LEFT JOIN product_variants pv ON pv.uid = bii.product_uid
WHERE r.related_client_ref = sqlc.arg(sale_client_ref)::text
  AND r.kind <> 'sales'
  AND r.cancelled_at IS NULL
  AND r.register_id <> sqlc.arg(exclude_register_id)::bigint
  AND bii.quantity < 0
GROUP BY bii.product_uid, pv.barcode, bii.unit_price, bii.discount
ORDER BY bii.unit_price, bii.discount;
