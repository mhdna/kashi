-- A staff member's viewing picture: the avatar the till's Attendance page
-- shows, picked for looks (a clear, centered face). It is not the face
-- photo in salesperson_photos: that one goes to the attendance machine for
-- recognition, this one never does. view_photo_sha on salespersons is what
-- the till syncs ('' without one); it changes with the picture.
CREATE TABLE salesperson_view_photos (
  salesperson_id bigint PRIMARY KEY REFERENCES salespersons(id) ON DELETE CASCADE,
  content_type text NOT NULL,
  data bytea NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE salespersons ADD COLUMN view_photo_sha text NOT NULL DEFAULT '';
