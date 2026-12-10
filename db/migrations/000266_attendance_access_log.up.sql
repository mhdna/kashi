-- The attendance machine's access log, sent by the branch's till: every
-- face, card or PIN at the door (staff punches, visitors, refused faces)
-- with its camera snapshot. Pictures are files under
-- ACCESS_LOG_STORAGE_DIR, not rows: a busy day is hundreds of them.
-- (branch_id, device_entry_id) is the machine's own entry id, so a till
-- resending is a no-op, and two tills of one branch never double an entry.
CREATE TABLE attendance_access_log (
  id bigserial PRIMARY KEY,
  branch_id bigint NOT NULL REFERENCES branches (id) ON DELETE CASCADE,
  register_id bigint REFERENCES branch_registers (id) ON DELETE SET NULL,
  device_entry_id bigint NOT NULL,
  device_user_id text NOT NULL DEFAULT '',
  name text NOT NULL DEFAULT '',
  salesperson_id bigint REFERENCES salespersons (id) ON DELETE SET NULL,
  -- The machine's access type: 4 face, 3 card, 2 PIN, 1 QR, ...
  method integer NOT NULL DEFAULT 0,
  door text NOT NULL DEFAULT '',
  -- 0 allowed, 1 refused.
  status integer NOT NULL DEFAULT 0,
  happened_at timestamptz,
  -- The machine's own day, which the page groups by.
  day date NOT NULL,
  -- The till has (or will send) a picture for this entry.
  has_picture boolean NOT NULL DEFAULT false,
  picture_path text NOT NULL DEFAULT '',
  picture_sha text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (branch_id, device_entry_id)
);

CREATE INDEX attendance_access_log_branch_day ON attendance_access_log (branch_id, day);
