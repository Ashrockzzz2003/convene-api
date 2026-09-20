-- name: InsertStatusUpdate :one
INSERT INTO status_update (
  id,
  org_id,
  target_type,
  target_id,
  title,
  message,
  category,
  severity,
  source,
  author_user_id,
  meta,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12
)
RETURNING
  id,
  org_id,
  target_type,
  target_id,
  title,
  message,
  category,
  severity,
  source,
  author_user_id,
  meta,
  created_at,
  updated_at;

-- name: GetStatusUpdateByID :one
SELECT
  id,
  org_id,
  target_type,
  target_id,
  title,
  message,
  category,
  severity,
  source,
  author_user_id,
  meta,
  created_at,
  updated_at
FROM status_update
WHERE id = $1;

-- name: UpdateStatusUpdate :one
UPDATE status_update
SET
  title = $2,
  message = $3,
  category = $4,
  severity = $5,
  meta = $6,
  updated_at = $7
WHERE id = $1
RETURNING
  id,
  org_id,
  target_type,
  target_id,
  title,
  message,
  category,
  severity,
  source,
  author_user_id,
  meta,
  created_at,
  updated_at;

-- name: DeleteStatusUpdate :exec
DELETE FROM status_update
WHERE id = $1;

-- name: ListStatusUpdatesByTarget :many
SELECT
  id,
  org_id,
  target_type,
  target_id,
  title,
  message,
  category,
  severity,
  source,
  author_user_id,
  meta,
  created_at,
  updated_at
FROM status_update
WHERE target_type = $1
  AND target_id = $2
ORDER BY created_at DESC;

-- name: ListStatusUpdatesByOrgID :many
SELECT
  id,
  org_id,
  target_type,
  target_id,
  title,
  message,
  category,
  severity,
  source,
  author_user_id,
  meta,
  created_at,
  updated_at
FROM status_update
WHERE org_id = $1
ORDER BY created_at DESC;
