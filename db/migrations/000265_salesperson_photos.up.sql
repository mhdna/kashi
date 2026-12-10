-- A face photo per staff member, sent by the till to the branch's attendance
-- machine. Kept in the database (they're small JPEGs, resized in the
-- browser) so no file storage is involved. photo_sha on salespersons is what
-- the till syncs: it changes with the photo, and is '' without one.
CREATE TABLE salesperson_photos (
  salesperson_id bigint PRIMARY KEY REFERENCES salespersons(id) ON DELETE CASCADE,
  content_type text NOT NULL,
  data bytea NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE salespersons ADD COLUMN photo_sha text NOT NULL DEFAULT '';
