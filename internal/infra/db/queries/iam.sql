-- name: ListPlatformRoleNamesForUser :many
SELECT
  r.name
FROM legacy_user_role AS lur
JOIN role AS r
  ON r.id = lur.role_id
WHERE lur.user_id = $1
  AND r.scope = 'PLATFORM';

-- name: ListOrgMembershipsForUser :many
SELECT
  o.id AS org_id,
  o.slug AS org_slug,
  r.name AS role_name
FROM org_member AS om
JOIN org AS o
  ON o.id = om.org_id
JOIN org_member_role AS omr
  ON omr.org_member_id = om.id
JOIN role AS r
  ON r.id = omr.role_id
WHERE om.user_id = $1
  AND om.state = 'active'
  AND r.scope = 'ORGANIZATION';
