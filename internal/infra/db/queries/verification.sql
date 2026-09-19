-- name: CreateVerification :exec
INSERT INTO verification (
  id,
  user_id,
  email_normalized,
  identifier,
  purpose,
  value,
  expires_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: InvalidateUnconsumedVerifications :exec
UPDATE verification
SET
  invalidated_at = $4,
  invalidation_reason = $5,
  updated_at = $4
WHERE user_id = $1
  AND identifier = $2
  AND purpose = $3
  AND consumed_at IS NULL
  AND invalidated_at IS NULL;

-- name: ConsumeVerificationByValue :one
UPDATE verification
SET
  consumed_at = $4,
  updated_at = $4
WHERE identifier = $1
  AND purpose = $2
  AND value = $3
  AND expires_at > $4
  AND consumed_at IS NULL
  AND invalidated_at IS NULL
RETURNING
  id,
  user_id,
  email_normalized;
