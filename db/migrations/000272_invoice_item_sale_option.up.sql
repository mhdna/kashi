-- What a till sold the line as, when the product asks: a season, or the stand
-- it came from (000271). '' for none, and on every line from before.
ALTER TABLE branch_invoice_items ADD COLUMN sale_option text NOT NULL DEFAULT '';
