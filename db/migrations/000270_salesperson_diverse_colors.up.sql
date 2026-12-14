-- The palette from 000112 was half reds, pinks and purples, and existing
-- salespersons kept their random pick, so a branch's active staff looked
-- alike (Centro had two pinks, two purples, two violets and two reds).
-- New palette: twelve hues spread around the wheel, ordered so each next
-- one is far from the ones before. Every salesperson whose colour came from
-- the old palette is recoloured, per branch, active ones first (by id), so a
-- branch's working staff all differ. A colour an admin picked by hand (not in
-- the old palette) is kept, and the palette skips it for that branch.
-- updated_at is bumped so tills pull the new colours.
CREATE OR REPLACE FUNCTION salesperson_palette() RETURNS text[] AS $$
    SELECT ARRAY['#1E88E5','#43A047','#EF6C00','#8E24AA','#00897B','#D81B60',
                 '#6D4C41','#3949AB','#827717','#E53935','#546E7A','#C79100'];
$$ LANGUAGE sql IMMUTABLE;

CREATE OR REPLACE FUNCTION pick_salesperson_color() RETURNS trigger AS $$
BEGIN
    IF NEW.color = '' THEN
        SELECT c INTO NEW.color
        FROM unnest(salesperson_palette()) WITH ORDINALITY AS p(c, n)
        ORDER BY (SELECT count(*) FROM salespersons s
                  WHERE s.branch_id IS NOT DISTINCT FROM NEW.branch_id
                    AND s.is_active AND upper(s.color) = p.c), n
        LIMIT 1;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

WITH old_palette(c) AS (
    SELECT unnest(ARRAY['#E53935','#D81B60','#8E24AA','#5E35B1','#3949AB','#1E88E5',
                        '#00838F','#00897B','#43A047','#F4511E','#6D4C41','#546E7A'])
),
ranked AS (
    SELECT s.id, s.branch_id,
           row_number() OVER (PARTITION BY s.branch_id ORDER BY s.is_active DESC, s.id) AS rn
    FROM salespersons s
    WHERE upper(s.color) IN (SELECT c FROM old_palette) OR s.color = ''
),
free AS (
    -- The new palette minus colours kept by hand in that branch, numbered.
    SELECT b.branch_id, p.c,
           row_number() OVER (PARTITION BY b.branch_id ORDER BY p.n) AS k,
           count(*) OVER (PARTITION BY b.branch_id) AS total
    FROM (SELECT DISTINCT branch_id FROM ranked) b
    CROSS JOIN unnest(salesperson_palette()) WITH ORDINALITY AS p(c, n)
    WHERE NOT EXISTS (
        SELECT 1 FROM salespersons k
        WHERE k.branch_id IS NOT DISTINCT FROM b.branch_id AND k.is_active
          AND upper(k.color) = p.c
          AND upper(k.color) NOT IN (SELECT c FROM old_palette))
)
UPDATE salespersons s
SET color = f.c, updated_at = now()
FROM ranked r
JOIN free f ON f.branch_id IS NOT DISTINCT FROM r.branch_id
           AND f.k = ((r.rn - 1) % f.total) + 1
WHERE s.id = r.id;
