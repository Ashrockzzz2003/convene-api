# For building API
[group("api")]
build-api:
  @go build -o bin/api ./cmd/api

# Read-only Convene MCP. Requires CONVENE_SESSION. CONVENE_BASE_URL defaults to local.
[group("api")]
build-mcp:
  @go build -o bin/mcp ./cmd/mcp

[group("api")]
mcp: build-mcp
  @./bin/mcp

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

# Apply Atlas migrations to the Cloud Run *dev* Neon database (.env.dev).
[group("db")]
migup-dev:
  ENV_FILE=".env.dev" ATLAS_ENV="{{ATLAS_ENV}}" ./deployment/scripts/migup-cloud.sh

# Apply Atlas migrations to the Cloud Run *prod* Neon database (.env.prod).
[group("db")]
migup-prod:
  ENV_FILE=".env.prod" ATLAS_ENV="{{ATLAS_ENV}}" ./deployment/scripts/migup-cloud.sh

# Seed platform admin + ACL on Cloud Run *dev* Neon (no demo rooms).
[group("db")]
seed-cloud-dev:
  ENV_FILE=".env.dev" ./deployment/scripts/seed-cloud-bootstrap.sh

# Seed platform admin + ACL on Cloud Run *prod* Neon (no demo rooms).
[group("db")]
seed-cloud-prod:
  ENV_FILE=".env.prod" ./deployment/scripts/seed-cloud-bootstrap.sh

# Build, push, and deploy the existing Cloud Run *dev* service (`convene-api`).
[group("api")]
api-deploy-dev:
  ENV_FILE=".env.dev" ./deployment/scripts/deploy-api.sh

# Build, push, and deploy the Cloud Run *prod* service (`convene-api-prod`).
[group("api")]
api-deploy-prod:
  ENV_FILE=".env.prod" ./deployment/scripts/deploy-api.sh

# Refuses to guess. Use api-deploy-dev or api-deploy-prod.
[group("api")]
api-deploy:
  @echo "Use just api-deploy-dev (existing URL) or just api-deploy-prod (new prod service)." >&2
  @exit 1
