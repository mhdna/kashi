-- Fixed prices and option deals have no meaning before this: they go, and the
-- rules that gave them give nothing.
CREATE OR REPLACE FUNCTION refresh_discount_rules(list_ids bigint[], product_ids bigint[]) RETURNS void AS $$
BEGIN
    -- The wanted table gains a column: one left by an earlier call this
    -- session has the old shape, so it is made afresh.
    DROP TABLE IF EXISTS discount_rule_wanted;
    CREATE TEMP TABLE discount_rule_wanted (
        discount_list_id bigint, product_variant_id bigint, rule_id bigint, discount smallint, deal_id bigint,
        deal_fallback_percent smallint
    ) ON COMMIT DROP;
    TRUNCATE discount_rule_wanted;

    -- The rules that are on, their lists lowercased (prefixes as LIKE
    -- patterns) once, so matching is plain array tests on each product
    -- rather than a function unpacking every rule's lists per product.
    INSERT INTO discount_rule_wanted
    WITH rules AS (
        SELECT r.id, r.discount_list_id, r.position, r.discount, r.deal_id, r.deal_fallback_percent, r.max_price,
               ARRAY(SELECT upper(x) || '%' FROM unnest(r.code_prefixes) x) AS prefixes,
               ARRAY(SELECT upper(x) || '%' FROM unnest(r.except_code_prefixes) x) AS except_prefixes,
               ARRAY(SELECT lower(x) FROM unnest(r.kinds) x) AS kinds,
               ARRAY(SELECT lower(x) FROM unnest(r.categories) x) AS categories,
               ARRAY(SELECT lower(x) FROM unnest(r.sub_categories) x) AS sub_categories,
               ARRAY(SELECT lower(x) FROM unnest(r.origins) x) AS origins,
               ARRAY(SELECT lower(x) FROM unnest(r.brands) x) AS brands
        FROM discount_list_rules r
        WHERE (list_ids IS NULL OR r.discount_list_id = ANY(list_ids))
          -- A rule that is off, or in a group that is off, decides nothing.
          AND r.is_enabled
          AND EXISTS (SELECT 1 FROM discount_list_rule_groups g WHERE g.id = r.group_id AND g.is_enabled)
    )
    SELECT DISTINCT ON (r.discount_list_id, f.product_variant_id)
           r.discount_list_id, f.product_variant_id, r.id, r.discount, r.deal_id, r.deal_fallback_percent
    FROM rules r
    JOIN discount_rule_facts f ON
            (cardinality(r.prefixes) = 0 OR f.code LIKE ANY (r.prefixes))
        AND NOT (f.code LIKE ANY (r.except_prefixes))
        AND (cardinality(r.kinds) = 0 OR f.kind = ANY (r.kinds))
        AND (cardinality(r.categories) = 0 OR f.category = ANY (r.categories))
        AND (cardinality(r.sub_categories) = 0 OR f.sub_category = ANY (r.sub_categories))
        AND (cardinality(r.origins) = 0 OR f.origin = ANY (r.origins))
        AND (cardinality(r.brands) = 0 OR f.brand = ANY (r.brands))
    -- What the variant sells for now: its price in the active price lists (the
    -- lowest, if in more than one). A variant in none has no price, so a rule
    -- with a limit never takes it. Looked up only for a rule with a limit.
    WHERE (r.max_price IS NULL OR r.max_price >= (
              SELECT min(i.price) FROM price_list_items i
              JOIN price_lists l ON l.id = i.price_list_id AND l.is_active
              WHERE i.product_variant_id = f.product_variant_id))
      AND (product_ids IS NULL OR f.product_id = ANY(product_ids))
      AND NOT EXISTS (SELECT 1 FROM discount_list_items m
                      WHERE m.discount_list_id = r.discount_list_id
                        AND m.product_variant_id = f.product_variant_id AND m.rule_id IS NULL)
      AND NOT EXISTS (SELECT 1 FROM discount_list_option_items m
                      WHERE m.discount_list_id = r.discount_list_id
                        AND m.product_variant_id = f.product_variant_id AND m.rule_id IS NULL)
    ORDER BY r.discount_list_id, f.product_variant_id, r.position, r.id;

    DELETE FROM discount_list_items i
    WHERE i.rule_id IS NOT NULL
      AND (list_ids IS NULL OR i.discount_list_id = ANY(list_ids))
      AND (product_ids IS NULL OR i.product_variant_id IN
           (SELECT id FROM product_variants WHERE product_id = ANY(product_ids)))
      AND NOT EXISTS (SELECT 1 FROM discount_rule_wanted w
                      WHERE w.discount_list_id = i.discount_list_id
                        AND w.product_variant_id = i.product_variant_id
                        AND w.rule_id = i.rule_id AND w.discount = i.discount
                        AND w.deal_id IS NOT DISTINCT FROM i.deal_id
                        AND w.deal_fallback_percent IS NOT DISTINCT FROM i.deal_fallback_percent
                        AND (w.discount > 0 OR w.deal_id IS NOT NULL));
    INSERT INTO discount_list_items (discount_list_id, product_variant_id, discount, rule_id, deal_id, deal_fallback_percent)
    SELECT w.discount_list_id, w.product_variant_id, w.discount, w.rule_id, w.deal_id, w.deal_fallback_percent
    FROM discount_rule_wanted w
    WHERE w.discount > 0 OR w.deal_id IS NOT NULL
    ON CONFLICT (discount_list_id, product_variant_id) DO NOTHING;

    -- Option rows, unchanged: a rule with a deal has no option discounts
    -- (the API refuses them), so it writes none.
    DELETE FROM discount_list_option_items i
    WHERE i.rule_id IS NOT NULL
      AND (list_ids IS NULL OR i.discount_list_id = ANY(list_ids))
      AND (product_ids IS NULL OR i.product_variant_id IN
           (SELECT id FROM product_variants WHERE product_id = ANY(product_ids)))
      AND NOT EXISTS (SELECT 1 FROM discount_rule_wanted w
                      JOIN discount_list_rule_options o ON o.rule_id = w.rule_id
                      WHERE w.discount_list_id = i.discount_list_id
                        AND w.product_variant_id = i.product_variant_id
                        AND w.rule_id = i.rule_id
                        AND o.sale_option_id = i.sale_option_id AND o.discount = i.discount);
    INSERT INTO discount_list_option_items (discount_list_id, product_variant_id, sale_option_id, discount, rule_id)
    SELECT w.discount_list_id, w.product_variant_id, o.sale_option_id, o.discount, w.rule_id
    FROM discount_rule_wanted w
    JOIN discount_list_rule_options o ON o.rule_id = w.rule_id
    ON CONFLICT (discount_list_id, product_variant_id, sale_option_id) DO NOTHING;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION mark_discount_rules_price_dirty() RETURNS trigger AS $$
DECLARE
    pid bigint;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM discount_list_rules WHERE max_price IS NOT NULL) THEN
        RETURN NULL;
    END IF;
    IF TG_TABLE_NAME = 'price_lists' THEN
        INSERT INTO discount_rules_dirty VALUES (0) ON CONFLICT DO NOTHING;
    ELSE
        SELECT product_id INTO pid FROM product_variants
        WHERE id = COALESCE(NEW.product_variant_id, OLD.product_variant_id);
        IF pid IS NOT NULL THEN
            INSERT INTO discount_rules_dirty VALUES (pid) ON CONFLICT DO NOTHING;
        END IF;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
CREATE OR REPLACE FUNCTION touch_discount_lists_for_deal() RETURNS trigger AS $$
BEGIN
    UPDATE discount_lists SET updated_at = clock_timestamp()
    WHERE id IN (SELECT discount_list_id FROM discount_list_items WHERE deal_id = NEW.id);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
DELETE FROM discount_list_option_items WHERE deal_id IS NOT NULL;
DELETE FROM discount_list_rule_options WHERE deal_id IS NOT NULL;
UPDATE discount_list_rules SET deal_id = NULL, deal_fallback_percent = NULL
WHERE deal_id IN (SELECT id FROM deals WHERE kind = 'bundle_price' AND buy_qty = 1);
DELETE FROM discount_list_items WHERE deal_id IN (SELECT id FROM deals WHERE kind = 'bundle_price' AND buy_qty = 1);
DELETE FROM deals WHERE kind = 'bundle_price' AND buy_qty = 1;
SET CONSTRAINTS ALL IMMEDIATE;
DROP TRIGGER discount_rules_dirty ON products;
CREATE TRIGGER discount_rules_dirty AFTER INSERT OR DELETE OR UPDATE OF code, is_active ON products
FOR EACH ROW EXECUTE FUNCTION mark_discount_rules_dirty();
DROP FUNCTION discount_rule_matches(discount_list_rules, discount_rule_facts);
DROP VIEW discount_rule_facts;
CREATE VIEW discount_rule_facts AS
SELECT pv.id AS product_variant_id,
       p.id AS product_id,
       upper(p.code) AS code,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 3), '')) AS kind,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 0), '')) AS category,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 1), '')) AS sub_category,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 8), '')) AS origin,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 2), '')) AS brand
FROM product_variants pv
JOIN products p ON p.id = pv.product_id
LEFT JOIN products_attributes pa ON pa.product_id = p.id
LEFT JOIN attributes_values av ON av.id = pa.attribute_value_id
WHERE p.is_active AND pv.is_active
GROUP BY pv.id, p.id;
CREATE FUNCTION discount_rule_matches(r discount_list_rules, f discount_rule_facts) RETURNS boolean AS $$
    SELECT (cardinality(r.code_prefixes) = 0
            OR EXISTS (SELECT 1 FROM unnest(r.code_prefixes) x WHERE f.code LIKE upper(x) || '%'))
       AND NOT EXISTS (SELECT 1 FROM unnest(r.except_code_prefixes) x WHERE f.code LIKE upper(x) || '%')
       AND (cardinality(r.kinds) = 0 OR f.kind IN (SELECT lower(x) FROM unnest(r.kinds) x))
       AND (cardinality(r.categories) = 0 OR f.category IN (SELECT lower(x) FROM unnest(r.categories) x))
       AND (cardinality(r.sub_categories) = 0 OR f.sub_category IN (SELECT lower(x) FROM unnest(r.sub_categories) x))
       AND (cardinality(r.origins) = 0 OR f.origin IN (SELECT lower(x) FROM unnest(r.origins) x))
       AND (cardinality(r.brands) = 0 OR f.brand IN (SELECT lower(x) FROM unnest(r.brands) x))
$$ LANGUAGE sql STABLE;
DROP FUNCTION discount_rule_word_pattern(text);
ALTER TABLE discount_list_rules DROP COLUMN over_price, DROP COLUMN name_words, DROP COLUMN ask_options;
ALTER TABLE discount_list_option_items DROP COLUMN asks, DROP COLUMN deal_id;
ALTER TABLE discount_list_rule_options DROP COLUMN deal_id;
ALTER TABLE deals DROP CONSTRAINT deals_check;
ALTER TABLE deals ADD CONSTRAINT deals_check CHECK (CASE kind
    WHEN 'buy_get' THEN get_qty >= 1 AND percent >= 1 AND bundle_price = 0
    WHEN 'bundle_price' THEN buy_qty >= 2 AND get_qty = 0 AND percent = 0 AND bundle_price > 0
    WHEN 'volume_percent' THEN buy_qty >= 2 AND get_qty = 0 AND percent >= 1 AND bundle_price = 0
END);
