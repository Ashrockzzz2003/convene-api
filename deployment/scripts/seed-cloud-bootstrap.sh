#!/usr/bin/env bash
# Seed platform admin + ACL verticals on a Cloud Neon database.
# Does not load demo rooms/users. Safe to re-run (ON CONFLICT).
# Usage:
#   ENV_FILE=.env.dev  ./deployment/scripts/seed-cloud-bootstrap.sh
#   ENV_FILE=.env.prod ./deployment/scripts/seed-cloud-bootstrap.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

ENV_FILE="${ENV_FILE:-}"
if [[ -z "$ENV_FILE" ]]; then
  echo "ENV_FILE is required (.env.dev or .env.prod)" >&2
  exit 1
fi
if [[ ! -f "$ENV_FILE" ]]; then
  echo "missing $ENV_FILE" >&2
  exit 1
fi

set -a
# shellcheck disable=SC1090
source "$ENV_FILE"
set +a

: "${CONVENNE_CLOUD_ENV:?CONVENNE_CLOUD_ENV is required in $ENV_FILE (dev or prod)}"
: "${DIRECT_DATABASE_URL:?DIRECT_DATABASE_URL required in $ENV_FILE}"

echo "==> Seeding platform admin on ${CONVENNE_CLOUD_ENV}"
docker run --rm -i postgres:16-alpine psql "$DIRECT_DATABASE_URL" < devtools/scripts/seed_platform_admin.sql
echo "==> Seeding ACL verticals on ${CONVENNE_CLOUD_ENV}"
docker run --rm -i postgres:16-alpine psql "$DIRECT_DATABASE_URL" < devtools/scripts/seed_acl_verticals.sql
echo "==> Bootstrap complete. Login: admin@gmail.com / acmamrita"
