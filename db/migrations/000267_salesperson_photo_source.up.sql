-- Where a staff photo came from: 'upload' (someone chose it in the Staff
-- dialog) or 'punch' (the attendance machine's snapshot of a successful face
-- punch, used while nobody uploaded one; api/attendance_access_log.go).
-- An upload always wins and a punch never replaces it. salespersons
-- carries the same value ('' without a photo) so the Staff dialog and the
-- till know without fetching the photo: a punch photo is never sent back to
-- the attendance machine, which already knows that face.
ALTER TABLE salesperson_photos ADD COLUMN source text NOT NULL DEFAULT 'upload'
  CHECK (source IN ('upload', 'punch'));
ALTER TABLE salespersons ADD COLUMN photo_source text NOT NULL DEFAULT '';
UPDATE salespersons SET photo_source = 'upload' WHERE photo_sha <> '';
