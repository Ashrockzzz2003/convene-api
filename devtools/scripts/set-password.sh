#!/usr/bin/env bash
# Set a Convene user's login password and (by default) clear demo_password.
#
# Usage:
#   ENV_FILE=.env.prod ./devtools/scripts/set-password.sh --email m_ritwik@cb.amrita.edu
#   ./devtools/scripts/set-password.sh --env prod --email m_ritwik@cb.amrita.edu --password 'new-pass'
#   ./devtools/scripts/set-password.sh --env all --email m_ritwik@cb.amrita.edu
#
# Password comes from --password, $PASSWORD, or a hidden prompt.
# Login accepts 8–32 characters. The new hash uses the same Argon2id as the API.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

usage() {
  sed -n '2,12p' "$0" | sed 's/^# \?//'
  exit 2
}

ENV_NAME=""
EMAIL=""
PASSWORD_ARG=""
KEEP_DEMO=0
DRY_RUN=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --env)
      ENV_NAME="${2:-}"
      shift 2
      ;;
    --email)
      EMAIL="${2:-}"
      shift 2
      ;;
    --password)
      PASSWORD_ARG="${2:-}"
      shift 2
      ;;
    --keep-demo)
      KEEP_DEMO=1
      shift
      ;;
    --dry-run)
      DRY_RUN=1
      shift
      ;;
    -h|--help)
      usage
      ;;
    *)
      echo "unknown argument: $1" >&2
      usage
      ;;
  esac
done

if [[ -z "$EMAIL" ]]; then
  echo "missing --email" >&2
  usage
fi

env_file_for() {
  case "$1" in
    prod) echo ".env.prod" ;;
    dev) echo ".env.dev" ;;
    *)
      echo "unknown --env $1 (use prod, dev, or all)" >&2
      exit 2
      ;;
  esac
}

files=()
if [[ -n "${ENV_FILE:-}" ]]; then
  files+=("$ENV_FILE")
elif [[ -z "$ENV_NAME" ]]; then
  echo "set ENV_FILE=.env.prod (or --env prod|dev|all)" >&2
  exit 2
elif [[ "$ENV_NAME" == "all" ]]; then
  files+=(".env.dev" ".env.prod")
else
  files+=("$(env_file_for "$ENV_NAME")")
fi

if [[ -n "$PASSWORD_ARG" ]]; then
  PASSWORD="$PASSWORD_ARG"
fi
if [[ "$DRY_RUN" -eq 0 && -z "${PASSWORD:-}" ]]; then
  if [[ ! -t 0 ]]; then
    echo "PASSWORD is required when stdin is not a terminal" >&2
    exit 2
  fi
  read -r -s -p "New password: " PASSWORD
  echo
  read -r -s -p "Confirm password: " PASSWORD_CONFIRM
  echo
  if [[ "$PASSWORD" != "$PASSWORD_CONFIRM" ]]; then
    echo "passwords do not match" >&2
    exit 1
  fi
fi
export PASSWORD="${PASSWORD:-}"

go_args=(--email "$EMAIL")
if [[ "$KEEP_DEMO" -eq 1 ]]; then
  go_args+=(--keep-demo)
fi
if [[ "$DRY_RUN" -eq 1 ]]; then
  go_args+=(--dry-run)
fi

for file in "${files[@]}"; do
  if [[ ! -f "$file" ]]; then
    echo "missing $file" >&2
    exit 1
  fi
  (
    set -a
    # shellcheck disable=SC1090
    source "$file"
    set +a
    : "${DIRECT_DATABASE_URL:?DIRECT_DATABASE_URL required in $file}"
    label="${CONVENNE_CLOUD_ENV:-$file}"
    echo "==> ${label} ($file)"
    go run ./devtools/setpassword --dsn "$DIRECT_DATABASE_URL" "${go_args[@]}"
  )
done
