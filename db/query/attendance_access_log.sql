-- name: CreateAttendanceAccessLogEntry :execrows
-- A repeat of an entry the branch already sent changes nothing.
INSERT INTO attendance_access_log (
  branch_id, register_id, device_entry_id, device_user_id, name, salesperson_id,
  method, door, status, happened_at, day, has_picture
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
ON CONFLICT (branch_id, device_entry_id) DO NOTHING;

-- name: GetAttendanceAccessLogEntry :one
SELECT * FROM attendance_access_log
WHERE branch_id = $1 AND device_entry_id = $2;

-- name: GetAttendanceAccessLogEntryByID :one
SELECT * FROM attendance_access_log
WHERE id = $1;

-- name: SetAttendanceAccessLogPicture :exec
UPDATE attendance_access_log
SET picture_path = $2, picture_sha = $3, has_picture = true
WHERE id = $1;

-- name: ListAttendanceAccessLog :many
-- One branch's day, newest first, with the linked staff member's current
-- name (the machine's spelling may be older or cut short).
SELECT l.id, l.branch_id, l.device_entry_id, l.device_user_id, l.name,
       l.salesperson_id, COALESCE(s.name, '')::text AS salesperson_name,
       l.method, l.door, l.status, l.happened_at, l.day,
       l.has_picture, (l.picture_path <> '')::boolean AS picture_ready
FROM attendance_access_log l
LEFT JOIN salespersons s ON s.id = l.salesperson_id
WHERE l.branch_id = $1 AND l.day = $2
ORDER BY l.device_entry_id DESC;

-- name: ListAttendanceAccessLogBefore :many
-- Entries past the keep window, for the daily clean-up.
SELECT id, picture_path FROM attendance_access_log
WHERE day < $1
ORDER BY id
LIMIT $2;

-- name: DeleteAttendanceAccessLogEntries :exec
DELETE FROM attendance_access_log
WHERE id = ANY(sqlc.arg(ids)::bigint[]);

-- name: LinkAttendanceAccessLogToSalesperson :execrows
-- Entries read before the person existed in kashi get linked once they do.
UPDATE attendance_access_log SET salesperson_id = sqlc.arg(salesperson_id)
WHERE branch_id = sqlc.arg(branch_id) AND device_user_id = sqlc.arg(device_user_id) AND salesperson_id IS NULL;

-- name: LatestAttendanceAccessLogFacePicture :one
-- The newest accepted face punch with a picture for one attendance ID.
SELECT * FROM attendance_access_log
WHERE branch_id = sqlc.arg(branch_id) AND device_user_id = sqlc.arg(device_user_id)
  AND method = 4 AND status = 0 AND picture_path <> ''
ORDER BY happened_at DESC NULLS LAST, id DESC
LIMIT 1;

-- name: ListAttendanceAccessLogFacePictureUserIDs :many
-- Attendance IDs with at least one accepted face punch picture.
SELECT DISTINCT device_user_id FROM attendance_access_log
WHERE branch_id = sqlc.arg(branch_id) AND method = 4 AND status = 0 AND picture_path <> '' AND device_user_id <> '';

-- name: ListAttendanceAccessLogPage :many
-- One branch's whole log, newest first, a page at a time: the entries before
-- the (day, device_entry_id) cursor, or from the newest when it is null,
-- that match the page's filter (all, staff, visitors, refused), the day
-- range (either end may be null) and the name search ('' for none).
SELECT l.id, l.branch_id, l.device_entry_id, l.device_user_id, l.name,
       l.salesperson_id, COALESCE(s.name, '')::text AS salesperson_name,
       l.method, l.door, l.status, l.happened_at, l.day,
       l.has_picture, (l.picture_path <> '')::boolean AS picture_ready
FROM attendance_access_log l
LEFT JOIN salespersons s ON s.id = l.salesperson_id
WHERE l.branch_id = sqlc.arg(branch_id)
  AND (sqlc.narg(before_day)::date IS NULL
       OR (l.day, l.device_entry_id) < (sqlc.narg(before_day)::date, sqlc.arg(before_entry)::bigint))
  AND (sqlc.arg(filter)::text = 'all'
       OR (sqlc.arg(filter)::text = 'staff' AND l.device_user_id <> '')
       OR (sqlc.arg(filter)::text = 'visitors' AND l.device_user_id = '')
       OR (sqlc.arg(filter)::text = 'refused' AND l.status <> 0))
  AND (sqlc.narg(from_day)::date IS NULL OR l.day >= sqlc.narg(from_day)::date)
  AND (sqlc.narg(to_day)::date IS NULL OR l.day <= sqlc.narg(to_day)::date)
  AND (sqlc.arg(search)::text = ''
       OR l.name ILIKE '%' || sqlc.arg(search)::text || '%'
       OR s.name ILIKE '%' || sqlc.arg(search)::text || '%')
ORDER BY l.day DESC, l.device_entry_id DESC
LIMIT sqlc.arg(page_size);

-- name: CountAttendanceAccessLog :one
-- The page's filter counts over one branch's log, within the same day range
-- and name search as ListAttendanceAccessLogPage.
SELECT COUNT(*)::bigint AS all_entries,
       COUNT(*) FILTER (WHERE l.device_user_id <> '')::bigint AS staff,
       COUNT(*) FILTER (WHERE l.device_user_id = '')::bigint AS visitors,
       COUNT(*) FILTER (WHERE l.status <> 0)::bigint AS refused
FROM attendance_access_log l
LEFT JOIN salespersons s ON s.id = l.salesperson_id
WHERE l.branch_id = sqlc.arg(branch_id)
  AND (sqlc.narg(from_day)::date IS NULL OR l.day >= sqlc.narg(from_day)::date)
  AND (sqlc.narg(to_day)::date IS NULL OR l.day <= sqlc.narg(to_day)::date)
  AND (sqlc.arg(search)::text = ''
       OR l.name ILIKE '%' || sqlc.arg(search)::text || '%'
       OR s.name ILIKE '%' || sqlc.arg(search)::text || '%');
