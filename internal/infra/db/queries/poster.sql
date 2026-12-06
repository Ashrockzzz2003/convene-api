-- name: InsertPoster :one
INSERT INTO poster (
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
)
VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $18
)
RETURNING
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at;

-- name: GetPosterByID :one
SELECT
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE id = $1;

-- name: GetPosterHeadByLineageID :one
SELECT
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE lineage_id = $1
ORDER BY version DESC
LIMIT 1;

-- name: GetPosterByLineageAndVersion :one
SELECT
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE lineage_id = $1
  AND version = $2;

-- name: ListPosterHeads :many
SELECT DISTINCT ON (lineage_id)
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE org_id = $1
ORDER BY lineage_id, version DESC;

-- name: ListPosterHeadsByVenueID :many
SELECT DISTINCT ON (lineage_id)
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE venue_id = $1
ORDER BY lineage_id, version DESC;

-- name: ListPosterHeadsByEventID :many
SELECT DISTINCT ON (lineage_id)
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE event_id = $1
ORDER BY lineage_id, version DESC;

-- name: ListPosterVersionsByLineageID :many
SELECT
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at
FROM poster
WHERE lineage_id = $1
ORDER BY version ASC;

-- name: UpdatePosterHeadStatus :one
UPDATE poster
SET
  status = $2,
  rejection_reason = $3,
  updated_at = $4
WHERE id = $1
  AND status = sqlc.arg(from_status)
RETURNING
  id,
  lineage_id,
  version,
  org_id,
  venue_id,
  event_id,
  title,
  details,
  poster_type,
  audience_type,
  status,
  venue_name,
  event_name,
  requested_by_user_id,
  assigned_designer,
  rejection_reason,
  due_at,
  created_at,
  updated_at;

-- name: InsertPosterAttachment :one
INSERT INTO poster_attachment (
  id,
  poster_id,
  name,
  kind,
  storage_key,
  size_bytes,
  dimensions,
  uploaded_by,
  created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING
  id,
  poster_id,
  name,
  kind,
  storage_key,
  size_bytes,
  dimensions,
  uploaded_by,
  created_at;

-- name: ListPosterAttachmentsByPosterID :many
SELECT
  id,
  poster_id,
  name,
  kind,
  storage_key,
  size_bytes,
  dimensions,
  uploaded_by,
  created_at
FROM poster_attachment
WHERE poster_id = $1
ORDER BY created_at ASC;

-- name: GetPosterAttachmentByIDAndLineage :one
SELECT
  a.id,
  a.poster_id,
  a.name,
  a.kind,
  a.storage_key,
  a.size_bytes,
  a.dimensions,
  a.uploaded_by,
  a.created_at,
  p.lineage_id
FROM poster_attachment AS a
JOIN poster AS p
  ON p.id = a.poster_id
WHERE a.id = $1
  AND p.lineage_id = $2;

-- name: InsertPosterComment :one
INSERT INTO poster_comment (
  id,
  poster_id,
  author_user_id,
  body,
  created_at
)
VALUES ($1, $2, $3, $4, $5)
RETURNING
  id,
  poster_id,
  author_user_id,
  body,
  created_at,
  deleted_at;

-- name: ListPosterCommentsByPosterID :many
SELECT
  id,
  poster_id,
  author_user_id,
  body,
  created_at,
  deleted_at
FROM poster_comment
WHERE poster_id = $1
  AND deleted_at IS NULL
ORDER BY created_at ASC;

-- name: InsertPosterTimeline :one
INSERT INTO poster_timeline (
  id,
  poster_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING
  id,
  poster_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at;

-- name: ListPosterTimelineByLineageID :many
SELECT
  t.id,
  t.poster_id,
  p.version,
  t.kind,
  t.message,
  t.detail,
  t.actor_user_id,
  t.occurred_at
FROM poster_timeline AS t
JOIN poster AS p
  ON p.id = t.poster_id
WHERE p.lineage_id = $1
ORDER BY t.occurred_at DESC;

-- name: ListPosterTimelineByPosterID :many
SELECT
  id,
  poster_id,
  kind,
  message,
  detail,
  actor_user_id,
  occurred_at
FROM poster_timeline
WHERE poster_id = $1
ORDER BY occurred_at DESC;

-- name: GetUserNameByID :one
SELECT
  id,
  name,
  email_normalized
FROM "user"
WHERE id = $1;
