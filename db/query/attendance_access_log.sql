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
