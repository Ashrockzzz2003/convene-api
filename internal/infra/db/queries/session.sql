-- name: CreateSession :exec
INSERT INTO session (
  id,
  user_id,
  identifier,
  token,
  audience,
  ip_address,
  user_agent,
  parent_session_id,
  impersonated_by,
  idle_expires_at,
  expires_at,
  last_seen_at,
  created_at,
  updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12, $12);

-- name: GetSessionForValidationByToken :one
SELECT
  s.id,
  s.user_id,
  s.identifier,
  s.audience,
  s.idle_expires_at,
  s.expires_at,
  s.last_seen_at,
  s.revoked_at,
  u.state,
  u.email_normalized,
  u.is_platform_administrator
FROM session AS s
JOIN "user" AS u
  ON u.id = s.user_id
WHERE s.token = $1;

-- name: RefreshSessionIdleExpiry :exec
UPDATE session
SET
  idle_expires_at = $3,
  last_seen_at = $2,
  updated_at = $2
WHERE id = $1
  AND revoked_at IS NULL
  AND idle_expires_at > $2
  AND expires_at > $2;

-- name: RevokeSessionForUser :exec
UPDATE session
SET
  revoked_at = $3,
  revocation_reason = $4,
  updated_at = $3
WHERE user_id = $1
  AND id = $2
  AND revoked_at IS NULL;

-- name: RevokeAllSessionsForUser :exec
UPDATE session
SET
  revoked_at = $2,
  revocation_reason = $3,
  updated_at = $2
WHERE user_id = $1
  AND revoked_at IS NULL;
