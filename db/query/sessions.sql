-- name: CreateSession :one
INSERT INTO sessions (
  id,
  username,
  refresh_token,
  user_agent,
  client_ip,
  is_blocked,
  expires_at
)
VALUES ( $1, $2, $3, $4, $5, $6, $7 )
RETURNING *;

-- name: GetSession :one
SELECT * FROM sessions
WHERE id = $1 LIMIT 1;

-- name: BlockUserSessions :exec
-- Ends every sign-in of a user: none can renew its access token any more.
UPDATE sessions SET is_blocked = true
WHERE username = $1 AND NOT is_blocked;
