-- Stands: the shop floor sells some stock by the rail or table it is on, not by
-- its code ("this rail is 50%, that one is $10"). A rule can now make the till
-- ask which stand a product came from, each answer giving its own percent or
-- deal, a fixed price included.
--
-- A fixed price is a deal: "1 for $10", a bundle of one. The till charges it only
-- when it is below the shelf price, like any bundle.
ALTER TABLE deals DROP CONSTRAINT deals_check;
ALTER TABLE deals ADD CONSTRAINT deals_check CHECK (CASE kind
    WHEN 'buy_get' THEN get_qty >= 1 AND percent >= 1 AND bundle_price = 0
    WHEN 'bundle_price' THEN buy_qty >= 1 AND get_qty = 0 AND percent = 0 AND bundle_price > 0
    WHEN 'volume_percent' THEN buy_qty >= 2 AND get_qty = 0 AND percent >= 1 AND bundle_price = 0
END);

-- An option gives a percent or a deal, never both, as a plain row does.
ALTER TABLE discount_list_rule_options ADD COLUMN deal_id bigint REFERENCES deals(id) ON DELETE RESTRICT;
ALTER TABLE discount_list_rule_options ADD CONSTRAINT discount_list_rule_options_deal_or_discount
    CHECK (deal_id IS NULL OR discount = 0);
ALTER TABLE discount_list_option_items ADD COLUMN deal_id bigint REFERENCES deals(id) ON DELETE RESTRICT;
ALTER TABLE discount_list_option_items ADD CONSTRAINT discount_list_option_items_deal_or_discount
    CHECK (deal_id IS NULL OR discount = 0);
CREATE INDEX discount_list_option_items_deal_idx ON discount_list_option_items (deal_id) WHERE deal_id IS NOT NULL;

-- Whether the till asks the rule's own options, in place of the ones the
-- product asks (product_sale_options). It is the list that asks, so only the
-- branches on the list are asked, and only while it is on.
ALTER TABLE discount_list_rules ADD COLUMN ask_options boolean NOT NULL DEFAULT false;
ALTER TABLE discount_list_option_items ADD COLUMN asks boolean NOT NULL DEFAULT false;

-- Two more conditions. name_words: the product name has one of these words or
-- phrases, whole ("bra" is not "bracelet"; a plural s is allowed). over_price:
-- sells for more than this many cents ("above $25").
ALTER TABLE discount_list_rules ADD COLUMN name_words text[] NOT NULL DEFAULT '{}';
ALTER TABLE discount_list_rules ADD COLUMN over_price bigint CHECK (over_price IS NULL OR over_price >= 0);

-- A word or phrase as the pattern its lowercased product name must match.
CREATE FUNCTION discount_rule_word_pattern(word text) RETURNS text AS $$
    SELECT '(^|[^a-z0-9])' || regexp_replace(lower(btrim(word)), '([^a-z0-9 ])', '\\\1', 'g') || 's?($|[^a-z0-9])'
$$ LANGUAGE sql IMMUTABLE;

CREATE OR REPLACE VIEW discount_rule_facts AS
SELECT pv.id AS product_variant_id,
       p.id AS product_id,
       upper(p.code) AS code,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 3), '')) AS kind,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 0), '')) AS category,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 1), '')) AS sub_category,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 8), '')) AS origin,
       lower(COALESCE(MAX(av.value) FILTER (WHERE pa.attribute_id = 2), '')) AS brand,
       lower(p.name) AS name
FROM product_variants pv
JOIN products p ON p.id = pv.product_id
LEFT JOIN products_attributes pa ON pa.product_id = p.id
LEFT JOIN attributes_values av ON av.id = pa.attribute_value_id
WHERE p.is_active AND pv.is_active
GROUP BY pv.id, p.id;

-- A product's name decides rules now, so renaming one re-runs them.
DROP TRIGGER discount_rules_dirty ON products;
CREATE TRIGGER discount_rules_dirty AFTER INSERT OR DELETE OR UPDATE OF code, name, is_active ON products
FOR EACH ROW EXECUTE FUNCTION mark_discount_rules_dirty();

-- A deal can be on option rows too.
CREATE OR REPLACE FUNCTION touch_discount_lists_for_deal() RETURNS trigger AS $$
BEGIN
    UPDATE discount_lists SET updated_at = clock_timestamp()
    WHERE id IN (SELECT discount_list_id FROM discount_list_items WHERE deal_id = NEW.id
                 UNION SELECT discount_list_id FROM discount_list_option_items WHERE deal_id = NEW.id);
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- As 000208, for either price limit.
CREATE OR REPLACE FUNCTION mark_discount_rules_price_dirty() RETURNS trigger AS $$
DECLARE
    pid bigint;
BEGIN
    IF NOT EXISTS (SELECT 1 FROM discount_list_rules WHERE max_price IS NOT NULL OR over_price IS NOT NULL) THEN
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

-- 000224's writer, with the new conditions, option deals and asking.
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
    -- MATERIALIZED is what makes it once: folded into the join, Postgres built
    -- the word patterns again for every product (minutes, not a second).
    INSERT INTO discount_rule_wanted
    WITH rules AS MATERIALIZED (
        SELECT r.id, r.discount_list_id, r.position, r.discount, r.deal_id, r.deal_fallback_percent, r.max_price, r.over_price,
               ARRAY(SELECT discount_rule_word_pattern(x) FROM unnest(r.name_words) x) AS name_patterns,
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
    ), facts AS MATERIALIZED (
        -- Once too: on a wrong row guess the planner works them out per rule.
        SELECT * FROM discount_rule_facts x
        WHERE product_ids IS NULL OR x.product_id = ANY(product_ids)
    )
    SELECT DISTINCT ON (r.discount_list_id, f.product_variant_id)
           r.discount_list_id, f.product_variant_id, r.id, r.discount, r.deal_id, r.deal_fallback_percent
    FROM rules r
    JOIN facts f ON
            (cardinality(r.prefixes) = 0 OR f.code LIKE ANY (r.prefixes))
        AND NOT (f.code LIKE ANY (r.except_prefixes))
        AND (cardinality(r.kinds) = 0 OR f.kind = ANY (r.kinds))
        AND (cardinality(r.categories) = 0 OR f.category = ANY (r.categories))
        AND (cardinality(r.sub_categories) = 0 OR f.sub_category = ANY (r.sub_categories))
        AND (cardinality(r.origins) = 0 OR f.origin = ANY (r.origins))
        AND (cardinality(r.brands) = 0 OR f.brand = ANY (r.brands))
        AND (cardinality(r.name_patterns) = 0 OR f.name ~ ANY (r.name_patterns))
    -- What the variant sells for now: its price in the active price lists (the
    -- lowest, if in more than one). A variant in none has no price, so a rule
    -- with a limit never takes it. Looked up only for a rule with a limit.
    WHERE (r.max_price IS NULL OR r.max_price >= (
              SELECT min(i.price) FROM price_list_items i
              JOIN price_lists l ON l.id = i.price_list_id AND l.is_active
              WHERE i.product_variant_id = f.product_variant_id))
      AND (r.over_price IS NULL OR r.over_price < (
              SELECT min(i.price) FROM price_list_items i
              JOIN price_lists l ON l.id = i.price_list_id AND l.is_active
              WHERE i.product_variant_id = f.product_variant_id))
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

    -- Option rows, each with its percent or its deal, and whether the till
    -- asks them. A rule whose plain row is a deal has none (the API refuses).
    DELETE FROM discount_list_option_items i
    WHERE i.rule_id IS NOT NULL
      AND (list_ids IS NULL OR i.discount_list_id = ANY(list_ids))
      AND (product_ids IS NULL OR i.product_variant_id IN
           (SELECT id FROM product_variants WHERE product_id = ANY(product_ids)))
      AND NOT EXISTS (SELECT 1 FROM discount_rule_wanted w
                      JOIN discount_list_rule_options o ON o.rule_id = w.rule_id
                      JOIN discount_list_rules r ON r.id = w.rule_id
                      WHERE w.discount_list_id = i.discount_list_id
                        AND w.product_variant_id = i.product_variant_id
                        AND w.rule_id = i.rule_id
                        AND o.sale_option_id = i.sale_option_id AND o.discount = i.discount
                        AND o.deal_id IS NOT DISTINCT FROM i.deal_id AND r.ask_options = i.asks);
    INSERT INTO discount_list_option_items (discount_list_id, product_variant_id, sale_option_id, discount, rule_id, deal_id, asks)
    SELECT w.discount_list_id, w.product_variant_id, o.sale_option_id, o.discount, w.rule_id, o.deal_id, r.ask_options
    FROM discount_rule_wanted w
    JOIN discount_list_rule_options o ON o.rule_id = w.rule_id
    JOIN discount_list_rules r ON r.id = w.rule_id
    ON CONFLICT (discount_list_id, product_variant_id, sale_option_id) DO NOTHING;
END;
$$ LANGUAGE plpgsql;
