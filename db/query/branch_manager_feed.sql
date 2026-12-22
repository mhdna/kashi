-- The till's Manager page (api/branch_manager_feed.go): what was done in
-- kashi to one branch, in three lists. Every query is held to branch_id, the
-- branch of the register asking. Each pages by keyset, like the home feeds:
-- the next page starts after the last row's (at, id).

-- name: ListBranchManagerCommands :many
-- Commands sent to the branch's tills. The payload, result and error stay
-- out: they can hold settings and passwords. Setting a login's PIN isn't listed.
SELECT c.id, c.created_at AS at, c.type, c.status, r.code AS register_code,
       COALESCE(u.name, '')::text AS user_name,
       COALESCE(u.avatar_color, '')::text AS user_avatar_color
FROM branch_commands c
JOIN branch_registers r ON r.id = c.register_id
LEFT JOIN users u ON u.id = c.issued_by
WHERE c.branch_id = sqlc.arg(branch_id)
  AND c.type <> 'set_branch_user_pin'
  AND (sqlc.narg(before_at)::timestamptz IS NULL
       OR (c.created_at, c.id) < (sqlc.narg(before_at)::timestamptz, sqlc.narg(before_id)::bigint))
ORDER BY c.created_at DESC, c.id DESC
LIMIT sqlc.arg(page_size);

-- name: ListBranchManagerUnknownItems :many
-- What was settled on the branch's unknown items: matched to a product, or
-- let through with no picture. One unit can have both, so an entry's id is
-- twice the slot's, plus one for the second kind.
SELECT e.id::bigint AS id, e.at::timestamptz AS at, e.kind::text AS kind,
       e.label::text AS label, e.product_name::text AS product_name,
       e.invoice_code::text AS invoice_code, e.user_name::text AS user_name
FROM (
  SELECT s.id * 2 AS id, s.resolved_at AS at,
         CASE WHEN s.auto_resolved THEN 'auto_resolved' ELSE 'resolved' END AS kind,
         s.label, COALESCE(p.name, '') AS product_name,
         COALESCE(bi.branch_invoice_code, '') AS invoice_code, '' AS user_name
  FROM unknown_item_slots s
  JOIN unknown_item_sessions sess ON sess.id = s.session_id
  LEFT JOIN branch_invoices bi ON bi.id = sess.branch_invoice_id
  LEFT JOIN product_variants pv ON pv.id = s.resolved_variant_id
  LEFT JOIN products p ON p.id = pv.product_id
  WHERE sess.branch_id = sqlc.arg(branch_id) AND s.resolved_at IS NOT NULL
  UNION ALL
  SELECT s.id * 2 + 1, s.waived_at, 'waived', s.label, '',
         COALESCE(bi.branch_invoice_code, ''), s.waived_by
  FROM unknown_item_slots s
  JOIN unknown_item_sessions sess ON sess.id = s.session_id
  LEFT JOIN branch_invoices bi ON bi.id = sess.branch_invoice_id
  WHERE sess.branch_id = sqlc.arg(branch_id) AND s.waived_at IS NOT NULL
) e
WHERE sqlc.narg(before_at)::timestamptz IS NULL
   OR (e.at, e.id) < (sqlc.narg(before_at)::timestamptz, sqlc.narg(before_id)::bigint)
ORDER BY e.at DESC, e.id DESC
LIMIT sqlc.arg(page_size);

-- name: ListBranchManagerChanges :many
-- Everything else done to the branch or one of its registers. Commands have
-- their own list. Logins (POS users) and register keys are left out, like
-- users and roles are from the home page's feed.
SELECT a.id, a.created_at AS at, a.method, a.route, a.summary, a.detail, a.repeat_count,
       COALESCE(r.code, '')::text AS register_code,
       COALESCE(u.name, '')::text AS user_name,
       COALESCE(u.avatar_color, '')::text AS user_avatar_color
FROM admin_activities a
LEFT JOIN branch_registers r ON r.id = a.entity_id AND a.route LIKE '/branch\_registers/:id%'
LEFT JOIN users u ON u.id = a.user_id
WHERE (a.branch_id = sqlc.arg(branch_id) OR r.branch_id = sqlc.arg(branch_id))
  AND a.route NOT LIKE '/branches/:id/commands%'
  AND a.route NOT LIKE '%user%' AND a.route NOT LIKE '%role%' AND a.route NOT LIKE '%rotate\_key%'
  AND (sqlc.narg(before_at)::timestamptz IS NULL
       OR (a.created_at, a.id) < (sqlc.narg(before_at)::timestamptz, sqlc.narg(before_id)::bigint))
ORDER BY a.created_at DESC, a.id DESC
LIMIT sqlc.arg(page_size);
