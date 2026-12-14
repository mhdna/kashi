-- Colours stay as they are (they are only looks); the trigger goes back to
-- the 000217 palette.
CREATE OR REPLACE FUNCTION pick_salesperson_color() RETURNS trigger AS $$
BEGIN
    IF NEW.color = '' THEN
        SELECT c INTO NEW.color
        FROM unnest(ARRAY['#E53935','#D81B60','#8E24AA','#5E35B1','#3949AB','#1E88E5',
                   '#00838F','#00897B','#43A047','#F4511E','#6D4C41','#546E7A']) WITH ORDINALITY AS p(c, n)
        ORDER BY (SELECT count(*) FROM salespersons s
                  WHERE s.branch_id IS NOT DISTINCT FROM NEW.branch_id AND upper(s.color) = p.c), n
        LIMIT 1;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP FUNCTION salesperson_palette();
