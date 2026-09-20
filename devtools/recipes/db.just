# Reset Neon/local demo DB to empty + platform admin + ACL verticals, then API-seed.
[group("db")]
reset-demo:
  #!/usr/bin/env bash
  set -euo pipefail
  if [[ -f .env.prod ]]; then
    set -a
    source .env.prod
    set +a
  fi
  : "${DIRECT_DATABASE_URL:=${DATABASE_URL:?set DATABASE_URL or .env.prod DIRECT_DATABASE_URL}}"
  URL="${DIRECT_DATABASE_URL}"
  echo "==> Truncating application tables"
  docker run --rm -i postgres:16-alpine psql "$URL" < devtools/scripts/reset_demo.sql
  echo "==> Seeding platform admin"
  docker run --rm -i postgres:16-alpine psql "$URL" < devtools/scripts/seed_platform_admin.sql
  echo "==> Seeding ACL verticals"
  docker run --rm -i postgres:16-alpine psql "$URL" < devtools/scripts/seed_acl_verticals.sql
  echo "==> Done. Login passwords: acmamrita (admin + any users after seed-demo + seed_demo_passwords)"

# Populate demo rows via HTTP API (requires reset-demo first + reachable API).
[group("db")]
seed-demo base_url="http://localhost:8080":
  #!/usr/bin/env bash
  set -euo pipefail
  BASE_URL="{{base_url}}" ./devtools/scripts/seed_demo_api.sh
  if [[ -f .env.prod ]]; then
    set -a
    source .env.prod
    set +a
  fi
  : "${DIRECT_DATABASE_URL:=${DATABASE_URL:?}}"
  echo "==> Pinning all demo passwords to acmamrita"
  docker run --rm -i postgres:16-alpine psql "$DIRECT_DATABASE_URL" < devtools/scripts/seed_demo_passwords.sql
