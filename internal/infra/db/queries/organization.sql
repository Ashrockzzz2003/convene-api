-- name: GetOrganizationByID :one
SELECT
  id,
  name,
  slug,
  logo,
  metadata,
  state,
  created_at,
  updated_at
FROM org
WHERE id = $1;

-- name: GetOrganizationBySlug :one
SELECT
  id,
  name,
  slug,
  logo,
  metadata,
  state,
  created_at,
  updated_at
FROM org
WHERE slug = $1;

-- name: CreateOrganization :exec
INSERT INTO org (
  id,
  name,
  slug,
  logo,
  metadata,
  created_at,
  updated_at
)
VALUES ($1, $2, $3, $4, $5, $6, $6);

-- name: AppendOrganizationStateHistory :exec
INSERT INTO org_state_history (
  id,
  org_id,
  state,
  changed_at,
  changed_by,
  reason
)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CreateOrganizationMember :exec
INSERT INTO org_member (
  id,
  org_id,
  user_id,
  created_at,
  updated_at
)
VALUES ($1, $2, $3, $4, $4);

-- name: UpsertOrganizationMember :one
INSERT INTO org_member (
  id,
  org_id,
  user_id,
  state,
  created_at,
  updated_at
)
VALUES ($1, $2, $3, 'active', $4, $4)
ON CONFLICT (org_id, user_id) DO UPDATE
SET
  state = 'active',
  updated_at = EXCLUDED.updated_at
RETURNING
  id,
  org_id,
  user_id,
  state,
  created_at,
  updated_at;

-- name: AppendOrganizationMemberStateHistory :exec
INSERT INTO org_member_state_history (
  id,
  org_member_id,
  state,
  changed_at,
  changed_by,
  reason
)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: CreateOrganizationInvite :exec
INSERT INTO org_invite (
  id,
  org_id,
  email_normalized,
  expires_at,
  created_at,
  updated_at,
  inviter_id
)
VALUES ($1, $2, $3, $4, $5, $5, $6);

-- name: ReplaceOrganizationHead :exec
INSERT INTO org_head (
  org_id,
  org_member_id,
  appointed_at,
  appointed_by
)
VALUES ($1, $2, $3, $4)
ON CONFLICT (org_id) DO UPDATE
SET
  org_member_id = EXCLUDED.org_member_id,
  appointed_at = EXCLUDED.appointed_at,
  appointed_by = EXCLUDED.appointed_by;
