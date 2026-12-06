-- name: GetOrgMemberByOrgIDAndUserID :one
SELECT
  id,
  org_id,
  user_id,
  state,
  created_at,
  updated_at
FROM org_member
WHERE org_id = $1
  AND user_id = $2;

-- name: ListOrgMemberIDsByUserID :many
SELECT
  id,
  org_id,
  user_id,
  state,
  created_at,
  updated_at
FROM org_member
WHERE user_id = $1
  AND state = 'active';
