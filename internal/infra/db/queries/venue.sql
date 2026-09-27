-- name: InsertVenue :one
INSERT INTO venue (
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $7
)
RETURNING
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at;

-- name: GetVenueByID :one
SELECT
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at
FROM venue
WHERE id = $1;

-- name: ListVenuesByOrgID :many
SELECT
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at
FROM venue
WHERE org_id = $1
  AND (
    sqlc.arg(include_hidden)::boolean
    OR is_hidden = false
  )
ORDER BY created_at DESC;

-- name: ListAllVenues :many
SELECT
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at
FROM venue
WHERE (
  sqlc.arg(include_hidden)::boolean
  OR is_hidden = false
)
ORDER BY created_at DESC;

-- name: UpdateVenue :one
UPDATE venue
SET
  name = $2,
  description = $3,
  meta = $4,
  is_hidden = $5,
  updated_at = $6
WHERE id = $1
RETURNING
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at;

-- name: SoftHideVenue :one
UPDATE venue
SET
  is_hidden = true,
  updated_at = $2
WHERE id = $1
  AND is_hidden = false
RETURNING
  id,
  org_id,
  name,
  description,
  meta,
  is_hidden,
  created_at,
  updated_at;
