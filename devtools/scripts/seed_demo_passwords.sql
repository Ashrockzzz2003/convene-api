-- Pin demo account passwords to: acmamrita
-- Argon2id from internal/pkg.Hash("acmamrita").

BEGIN;

UPDATE auth_identity
SET
  password_hash = '$argon2id$v=19$m=65536,t=1,p=4$ga1vasV9hZUAq9+dgQq7gw$q8TrNPdlqtT81a+Z/GyYFN9ff2zhsHaaaFTVmD49g7E',
  updated_at = now();

COMMIT;
