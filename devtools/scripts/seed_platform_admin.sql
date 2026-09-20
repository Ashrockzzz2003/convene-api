-- Development-only platform administrator seed.
-- Login email: admin@gmail.com
-- Password: acmamrita
--
-- The login endpoint requires 8–32 character passwords. The hash below is
-- Argon2id from internal/pkg.Hash("acmamrita").

BEGIN;

INSERT INTO "user" (
  id,
  name,
  email_normalized,
  email_verified,
  is_platform_administrator,
  state
)
VALUES (
  '0198c2d0-0000-7000-8000-000000000042',
  'admin',
  'admin@gmail.com',
  true,
  true,
  'active'
)
ON CONFLICT (id) DO UPDATE
SET
  name = EXCLUDED.name,
  email_normalized = EXCLUDED.email_normalized,
  email_verified = true,
  is_platform_administrator = true,
  state = 'active',
  suspended_at = NULL,
  suspension_reason = NULL,
  suspended_by = NULL,
  updated_at = now();

INSERT INTO auth_identity (
  id,
  user_id,
  password_hash
)
VALUES (
  '0198c2d0-0000-7000-8000-000000000043',
  '0198c2d0-0000-7000-8000-000000000042',
  '$argon2id$v=19$m=65536,t=1,p=4$ga1vasV9hZUAq9+dgQq7gw$q8TrNPdlqtT81a+Z/GyYFN9ff2zhsHaaaFTVmD49g7E'
)
ON CONFLICT (user_id) DO UPDATE
SET
  password_hash = EXCLUDED.password_hash,
  updated_at = now();

COMMIT;
