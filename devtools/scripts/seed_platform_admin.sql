-- Development-only platform administrator seed.
-- Login: admin
-- Password: admin
--
-- The current login endpoint calls its identity field "email", so use `admin`
-- in that field. The password below is an Argon2id hash produced by
-- internal/pkg.Hash("admin").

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
  '$argon2id$v=19$m=65536,t=1,p=4$ZMxpKyPaHDWrHuDkIcrsLQ$OAkYGfQBkj4UHE5CLVtjwfoH2w3M5Fxj4tsxe83jOk4'
)
ON CONFLICT (user_id) DO UPDATE
SET
  password_hash = EXCLUDED.password_hash,
  updated_at = now();

COMMIT;
