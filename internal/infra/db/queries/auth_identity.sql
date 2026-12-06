-- name: CreateUserAccount :one
INSERT INTO "user" (id, name, email_normalized)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateVerifiedUserAccount :one
INSERT INTO "user" (id, name, email_normalized, email_verified)
VALUES ($1, $2, $3, true)
RETURNING *;

-- name: CreateEmailPasswordIdentity :one
INSERT INTO auth_identity (
  id, user_id, password_hash
)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateAuthIdentityPasswordHash :exec
UPDATE auth_identity
SET
  password_hash = $2,
  updated_at = now()
WHERE user_id = $1;

-- name: ClearUserDemoPassword :exec
UPDATE "user"
SET
  demo_password = false,
  updated_at = now()
WHERE id = $1;

-- name: GetUserByEmailNormalized :one
SELECT
  id,
  name,
  email_normalized,
  email_verified,
  phone,
  state
FROM "user"
WHERE email_normalized = $1;

-- name: GetUserIdentityByEmailForUpdate :one
SELECT
  ai.user_id,
  ai.password_hash,
  u.email_normalized,
  u.email_verified,
  u.state,
  u.is_platform_administrator
FROM auth_identity AS ai
JOIN "user" AS u
  ON u.id = ai.user_id
WHERE u.email_normalized = $1
FOR UPDATE OF u;

-- name: MarkUserEmailVerified :one
UPDATE "user"
SET
  email_verified = true,
  updated_at = $2
WHERE id = $1
  AND state = 'active'
  AND email_verified = false
RETURNING id;

-- name: SuspendUserAccount :exec
UPDATE "user"
SET
  state = 'suspended',
  suspended_at = $2,
  suspension_reason = $3,
  suspended_by = $4,
  updated_at = $2
WHERE id = $1
  AND state = 'active';

-- name: RestoreUserAccount :exec
UPDATE "user"
SET
  state = 'active',
  suspended_at = NULL,
  suspension_reason = NULL,
  suspended_by = NULL,
  updated_at = $2
WHERE id = $1
  AND state = 'suspended';
