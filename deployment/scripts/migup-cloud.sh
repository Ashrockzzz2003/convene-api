#!/usr/bin/env bash
# Apply Atlas migrations to a Cloud Run environment's Neon database.
# Usage:
#   ENV_FILE=.env.dev  ./deployment/scripts/migup-cloud.sh
#   ENV_FILE=.env.prod ./deployment/scripts/migup-cloud.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

ENV_FILE="${ENV_FILE:-}"
if [[ -z "$ENV_FILE" ]]; then
  echo "ENV_FILE is required (.env.dev or .env.prod). Use just migup-dev or just migup-prod." >&2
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
: "${ATLAS_DEV_DATABASE_URL:?ATLAS_DEV_DATABASE_URL required in $ENV_FILE}"
export DATABASE_URL="$DIRECT_DATABASE_URL"

echo "==> Migrating ${CONVENNE_CLOUD_ENV} (revisions in public)"
atlas migrate apply --env "${ATLAS_ENV:-api}" --revisions-schema public
