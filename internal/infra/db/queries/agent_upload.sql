-- name: InsertAgentUpload :one
INSERT INTO agent_upload (
  id,
  uploaded_by,
  thread_id,
  original_name,
  content_type,
  storage_key,
  size_bytes,
  created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING
  id,
  uploaded_by,
  thread_id,
  original_name,
  content_type,
  storage_key,
  size_bytes,
  created_at;

-- name: UpdateAgentUploadObject :one
UPDATE agent_upload
SET
  content_type = $2,
  size_bytes = $3,
  created_at = $4
WHERE id = $1
RETURNING
  id,
  uploaded_by,
  thread_id,
  original_name,
  content_type,
  storage_key,
  size_bytes,
  created_at;

-- name: GetAgentUploadByID :one
SELECT
  id,
  uploaded_by,
  thread_id,
  original_name,
  content_type,
  storage_key,
  size_bytes,
  created_at
FROM agent_upload
WHERE id = $1;

-- name: GetAgentUploadByUploaderThreadName :one
SELECT
  id,
  uploaded_by,
  thread_id,
  original_name,
  content_type,
  storage_key,
  size_bytes,
  created_at
FROM agent_upload
WHERE uploaded_by = $1
  AND thread_id = $2
  AND original_name = $3;

-- name: ListAgentUploadsByUploaderAndThread :many
SELECT
  id,
  uploaded_by,
  thread_id,
  original_name,
  content_type,
  storage_key,
  size_bytes,
  created_at
FROM agent_upload
WHERE uploaded_by = $1
  AND thread_id = $2
ORDER BY created_at ASC;
