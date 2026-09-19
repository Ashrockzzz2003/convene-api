-- name: ClaimIdempotencyRecord :one
INSERT INTO idempotency_record (
  id,
  actor_user_id,
  operation,
  idempotency_key_hash,
  request_payload_hash,
  expires_at
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (operation, idempotency_key_hash) DO UPDATE
SET idempotency_key_hash = idempotency_record.idempotency_key_hash
RETURNING
  id,
  request_payload_hash,
  completed_at,
  expires_at;

-- name: CompleteIdempotencyRecord :exec
UPDATE idempotency_record
SET completed_at = $2
WHERE id = $1
  AND completed_at IS NULL;
