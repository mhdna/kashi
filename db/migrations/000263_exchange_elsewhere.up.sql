-- A till can exchange a sale another register made (kashi-pos
-- exchange_elsewhere.go). Its return names that sale by client_ref alone, so
-- finding a sale, and the returns of a sale, by ref needs these.
CREATE INDEX IF NOT EXISTS idx_branch_invoices_client_ref ON branch_invoices (client_ref);
CREATE INDEX IF NOT EXISTS idx_branch_invoices_related_client_ref ON branch_invoices (related_client_ref) WHERE related_client_ref IS NOT NULL;
