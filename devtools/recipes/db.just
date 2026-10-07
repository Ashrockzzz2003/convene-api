# Reset Neon/local demo DB to empty + platform admin + ACL verticals, then API-seed.
# Defaults to Cloud Run *dev* (.env.dev). Refuses to run against prod.
[group("db")]
reset-demo:
  #!/usr/bin/env bash
  set -euo pipefail
  if [[ -f .env.dev ]]; then
    set -a
    source .env.dev
    set +a
  elif [[ -f .env.prod ]]; then
    echo "refusing to reset-demo: .env.dev missing and .env.prod would be treated as prod" >&2
    exit 1
  fi
  if [[ "${CONVENNE_CLOUD_ENV:-}" == "prod" ]]; then
    echo "refusing to reset-demo against prod" >&2
    exit 1
  fi
  : "${DIRECT_DATABASE_URL:=${DATABASE_URL:?set DATABASE_URL or .env.dev DIRECT_DATABASE_URL}}"
  URL="${DIRECT_DATABASE_URL}"
  echo "==> Truncating application tables"
  docker run --rm -i postgres:16-alpine psql "$URL" < devtools/scripts/reset_demo.sql
  echo "==> Seeding platform admin"
  docker run --rm -i postgres:16-alpine psql "$URL" < devtools/scripts/seed_platform_admin.sql
  echo "==> Seeding ACL verticals"
  docker run --rm -i postgres:16-alpine psql "$URL" < devtools/scripts/seed_acl_verticals.sql
  echo "==> Done. Login passwords: acmamrita (admin + any users after seed-demo + seed_demo_passwords)"

# Populate demo rows via HTTP API (requires reset-demo first + reachable API).
# Pins passwords on Cloud Run *dev* Neon (.env.dev), never prod.
[group("db")]
seed-demo base_url="http://localhost:8080":
  #!/usr/bin/env bash
  set -euo pipefail
  BASE_URL="{{base_url}}" ./devtools/scripts/seed_demo_api.sh
  if [[ -f .env.dev ]]; then
    set -a
    source .env.dev
    set +a
  fi
  if [[ "${CONVENNE_CLOUD_ENV:-}" == "prod" ]]; then
    echo "refusing to pin demo passwords against prod" >&2
    exit 1
  fi
  : "${DIRECT_DATABASE_URL:=${DATABASE_URL:?}}"
  echo "==> Pinning all demo passwords to acmamrita"
  docker run --rm -i postgres:16-alpine psql "$DIRECT_DATABASE_URL" < devtools/scripts/seed_demo_passwords.sql

# Set one user's password (Argon2id) and clear demo_password.
# Password from $PASSWORD or a hidden prompt. target: prod | dev | all
[group("db")]
set-password target email:
  #!/usr/bin/env bash
  set -euo pipefail
  ./devtools/scripts/set-password.sh --env "{{target}}" --email "{{email}}"
