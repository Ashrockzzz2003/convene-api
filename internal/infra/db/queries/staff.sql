-- name: GetUserByID :one
SELECT
  id,
  name,
  email_normalized,
  email_verified,
  phone,
  user_type,
  conference_role,
  affiliation,
  demo_password,
  state,
  is_platform_administrator,
  created_at,
  updated_at
FROM "user"
WHERE id = $1;

-- name: ListUserProfilesByEmails :many
SELECT
  email_normalized,
  user_type,
  conference_role
FROM "user"
WHERE email_normalized = ANY(sqlc.arg('emails')::text[]);

-- name: ListUsers :many
SELECT
  id,
  name,
  email_normalized,
  email_verified,
  phone,
  user_type,
  conference_role,
  affiliation,
  demo_password,
  state,
  is_platform_administrator,
  created_at,
  updated_at
FROM "user"
ORDER BY name ASC, created_at ASC;

-- name: ListUsersByOrgIDs :many
SELECT DISTINCT
  u.id,
  u.name,
  u.email_normalized,
  u.email_verified,
  u.phone,
  u.user_type,
  u.conference_role,
  u.affiliation,
  u.demo_password,
  u.state,
  u.is_platform_administrator,
  u.created_at,
  u.updated_at
FROM "user" AS u
JOIN org_member AS om
  ON om.user_id = u.id
WHERE om.org_id = ANY($1::uuid[])
  AND om.state = 'active'
ORDER BY u.name ASC, u.created_at ASC;

-- name: UpdateUserProfile :one
UPDATE "user"
SET
  name = COALESCE(sqlc.narg('name'), name),
  phone = COALESCE(sqlc.narg('phone'), phone),
  user_type = COALESCE(sqlc.narg('user_type'), user_type),
  conference_role = CASE
    WHEN sqlc.narg('update_conference_role')::boolean IS TRUE THEN sqlc.narg('conference_role')
    ELSE conference_role
  END,
  affiliation = CASE
    WHEN sqlc.narg('update_affiliation')::boolean IS TRUE THEN sqlc.narg('affiliation')
    ELSE affiliation
  END,
  demo_password = COALESCE(sqlc.narg('demo_password'), demo_password),
  updated_at = $2
WHERE id = $1
RETURNING
  id,
  name,
  email_normalized,
  email_verified,
  phone,
  user_type,
  conference_role,
  affiliation,
  demo_password,
  state,
  is_platform_administrator,
  created_at,
  updated_at;

-- name: GetOrganizationRoleByName :one
SELECT
  id,
  name,
  scope,
  org_id,
  description,
  created_at
FROM role
WHERE name = $1
  AND scope = 'ORGANIZATION';

-- name: UpsertOrgMemberRole :exec
INSERT INTO org_member_role (
  org_member_id,
  role_id,
  created_at
)
VALUES ($1, $2, $3)
ON CONFLICT (org_member_id) DO UPDATE
SET
  role_id = EXCLUDED.role_id;

-- name: ListOrgMembershipsForUsers :many
SELECT
  om.user_id,
  o.id AS org_id,
  o.slug AS org_slug,
  r.name AS role_name,
  om.id AS org_member_id,
  om.state AS member_state
FROM org_member AS om
JOIN org AS o
  ON o.id = om.org_id
LEFT JOIN org_member_role AS omr
  ON omr.org_member_id = om.id
LEFT JOIN role AS r
  ON r.id = omr.role_id
  AND r.scope = 'ORGANIZATION'
WHERE om.user_id = ANY($1::uuid[])
  AND om.state = 'active'
ORDER BY o.slug ASC;

-- name: SoftDeleteOrgMember :exec
UPDATE org_member
SET
  state = 'removed',
  updated_at = $2
WHERE id = $1
  AND state = 'active';

-- name: ReactivateOrgMember :exec
UPDATE org_member
SET
  state = 'active',
  updated_at = $2
WHERE id = $1
  AND state = 'removed';
