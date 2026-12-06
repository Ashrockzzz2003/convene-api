-- name: InsertStaffAllotment :one
INSERT INTO staff_allotment (
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $12
)
RETURNING
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at;

-- name: GetStaffAllotmentByID :one
SELECT
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at
FROM staff_allotment
WHERE id = $1;

-- name: ListStaffAllotmentsByTarget :many
SELECT
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at
FROM staff_allotment
WHERE target_type = $1
  AND target_id = $2
ORDER BY created_at DESC;

-- name: UpdateStaffAllotment :one
UPDATE staff_allotment
SET
  org_member_id = $2,
  venue_id = $3,
  title = $4,
  description = $5,
  status = $6,
  start_at = $7,
  end_at = $8,
  updated_at = $9
WHERE id = $1
  AND status = sqlc.arg(from_status)
RETURNING
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at;

-- name: DeleteStaffAllotment :exec
DELETE FROM staff_allotment
WHERE id = $1;

-- name: ListStaffAllotmentsByOrgID :many
SELECT
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at
FROM staff_allotment
WHERE org_id = $1
ORDER BY created_at DESC;

-- name: ListStaffAllotmentsByVenueID :many
SELECT
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at
FROM staff_allotment
WHERE venue_id = $1
ORDER BY created_at DESC;

-- name: ListStaffAllotmentsByOrgMemberIDs :many
SELECT
  id,
  org_id,
  org_member_id,
  target_type,
  target_id,
  venue_id,
  title,
  description,
  status,
  start_at,
  end_at,
  created_at,
  updated_at
FROM staff_allotment
WHERE org_member_id = ANY($1::uuid[])
ORDER BY created_at DESC;
