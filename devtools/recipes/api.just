# For building API
[group("api")]
build-api:
  @go build -o bin/api ./cmd/api

# For running API server with HMR
[group("api")]
apihot:
  @air -c .air.api.toml

# For running API server (local / prod binary)
[group("api")]
api env="prod": build-api
  @APP_ID="convene-dev-api" ENVIRONMENT="{{env}}" ./bin/api

# Build the Cloud Run API image locally (no push).
[group("api")]
api-image:
  docker build --platform=linux/amd64 -f deployment/images/api/Dockerfile -t convene-api:local .

# Apply Atlas migrations using DIRECT_DATABASE_URL from .env.prod
[group("db")]
migup-prod:
  #!/usr/bin/env bash
  set -euo pipefail
  if [[ ! -f .env.prod ]]; then
    echo "missing .env.prod — copy deployment/env.prod.example and fill Neon URLs" >&2
    exit 1
  fi
  set -a
  source .env.prod
  set +a
  : "${DIRECT_DATABASE_URL:?DIRECT_DATABASE_URL required in .env.prod}"
  : "${ATLAS_DEV_DATABASE_URL:?ATLAS_DEV_DATABASE_URL required in .env.prod}"
  export DATABASE_URL="$DIRECT_DATABASE_URL"
  # Neon: keep revisions table in public (avoids schema/table name clash)
  atlas migrate apply --env "{{ATLAS_ENV}}" --revisions-schema public

# Build, push, and deploy convene-api to GCP Cloud Run (requires .env.prod PROJECT_ID).
[group("api")]
api-deploy:
  ./deployment/scripts/deploy-api.sh
