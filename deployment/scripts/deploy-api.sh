#!/usr/bin/env bash
# Deploy convene-api to a Cloud Run environment.
# Usage:
#   ENV_FILE=.env.dev  ./deployment/scripts/deploy-api.sh
#   ENV_FILE=.env.prod ./deployment/scripts/deploy-api.sh
# Prefer the just wrappers: `just api-deploy-dev` / `just api-deploy-prod`.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

ENV_FILE="${ENV_FILE:-}"
if [[ -z "$ENV_FILE" ]]; then
  echo "ENV_FILE is required (.env.dev or .env.prod). Use just api-deploy-dev or just api-deploy-prod." >&2
  exit 1
fi
if [[ ! -f "$ENV_FILE" ]]; then
  echo "missing $ENV_FILE — copy deployment/env.dev.example or deployment/env.prod.example" >&2
  exit 1
fi

set -a
# shellcheck disable=SC1090
source "$ENV_FILE"
set +a

: "${PROJECT_ID:?PROJECT_ID is required in $ENV_FILE}"
: "${CONVENNE_CLOUD_ENV:?CONVENNE_CLOUD_ENV is required in $ENV_FILE (dev or prod)}"
REGION="${REGION:-us-central1}"
SERVICE="${SERVICE:?SERVICE is required in $ENV_FILE}"
REPO="${REPO:-convene}"
IMAGE_TAG="${IMAGE_TAG:-$(git rev-parse --short HEAD 2>/dev/null || echo latest)}"
IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${REPO}/${SERVICE}:${IMAGE_TAG}"
IMAGE_LATEST="${REGION}-docker.pkg.dev/${PROJECT_ID}/${REPO}/${SERVICE}:latest"
DESCRIPTION="${CLOUD_RUN_DESCRIPTION:-Convene API (${CONVENNE_CLOUD_ENV})}"
APP_ID="${APP_ID:-convene-api-${CONVENNE_CLOUD_ENV}}"

: "${DATABASE_URL:?DATABASE_URL is required (Neon pooled URL)}"
: "${AWS_ENDPOINT_URL_S3:?AWS_ENDPOINT_URL_S3 is required (Neon Object Storage endpoint)}"
: "${AWS_ACCESS_KEY_ID:?AWS_ACCESS_KEY_ID is required}"
: "${AWS_SECRET_ACCESS_KEY:?AWS_SECRET_ACCESS_KEY is required}"
: "${AWS_REGION:?AWS_REGION is required}"
: "${S3_BUCKET:?S3_BUCKET is required}"

echo "==> Target ${CONVENNE_CLOUD_ENV}: Cloud Run ${SERVICE} (image ${IMAGE})"

echo "==> Ensuring Artifact Registry repo ${REPO} in ${REGION}"
if ! gcloud artifacts repositories describe "$REPO" \
  --project="$PROJECT_ID" \
  --location="$REGION" >/dev/null 2>&1; then
  gcloud artifacts repositories create "$REPO" \
    --project="$PROJECT_ID" \
    --location="$REGION" \
    --repository-format=docker \
    --description="Convene container images"
fi

echo "==> Configuring docker auth for Artifact Registry"
gcloud auth configure-docker "${REGION}-docker.pkg.dev" --quiet

echo "==> Building ${IMAGE} (linux/amd64 for Cloud Run)"
docker build \
  --platform=linux/amd64 \
  -f deployment/images/api/Dockerfile \
  -t "$IMAGE" \
  -t "$IMAGE_LATEST" \
  .

echo "==> Pushing ${IMAGE}"
docker push "$IMAGE"
docker push "$IMAGE_LATEST"

# YAML env file avoids & / special-char breakage in --set-env-vars
ENV_YAML="$(mktemp)"
trap 'rm -f "$ENV_YAML"' EXIT
python3 - "$ENV_YAML" <<'PY'
import os, sys
path = sys.argv[1]
env_name = os.environ["CONVENNE_CLOUD_ENV"]
data = {
    "APP_ID": os.environ.get("APP_ID", f"convene-api-{env_name}"),
    "ENVIRONMENT": os.environ.get("ENVIRONMENT", "prod"),
    "CONFIG_PATH": os.environ.get("CONFIG_PATH", "/app/config/api/config.prod.toml"),
    "DATABASE_URL": os.environ["DATABASE_URL"],
    "AWS_ENDPOINT_URL_S3": os.environ["AWS_ENDPOINT_URL_S3"],
    "AWS_ACCESS_KEY_ID": os.environ["AWS_ACCESS_KEY_ID"],
    "AWS_SECRET_ACCESS_KEY": os.environ["AWS_SECRET_ACCESS_KEY"],
    "AWS_REGION": os.environ["AWS_REGION"],
    "S3_BUCKET": os.environ["S3_BUCKET"],
}
for optional in (
    "CORS_ALLOWED_ORIGINS",
    "DB_POOL_MAX_CONNS",
    "ACCOMMODATION_PARTNER_API_KEYS",
    "ACCOMMODATION_HOLD_TTL_MINUTES",
    "ACM_COMPUTE_DATABASE_URL",
    "SMTP_HOST",
    "SMTP_PORT",
    "SMTP_USERNAME",
    "SMTP_PASSWORD",
    "SMTP_FROM",
    "STUDIO_BASE_URL",
    "MCP_ACTION_TTL_MINUTES",
    "MCP_REQUIRE_CONTEXT_LINK",
):
    v = os.environ.get(optional)
    if v:
        data[optional] = v
try:
    import yaml
    with open(path, "w") as f:
        yaml.safe_dump(data, f, default_flow_style=False)
except ImportError:
    with open(path, "w") as f:
        for k, v in data.items():
            esc = v.replace("\\", "\\\\").replace('"', '\\"')
            f.write(f'{k}: "{esc}"\n')
PY

echo "==> Deploying Cloud Run service ${SERVICE} (${CONVENNE_CLOUD_ENV})"
# New revision gets no live traffic until smoke passes, so a bad boot cannot
# take down the current revision.
gcloud run deploy "$SERVICE" \
  --project="$PROJECT_ID" \
  --region="$REGION" \
  --image="$IMAGE" \
  --platform=managed \
  --allow-unauthenticated \
  --port=8080 \
  --cpu=1 \
  --memory=512Mi \
  --min-instances=0 \
  --max-instances=5 \
  --timeout=300 \
  --cpu-boost \
  --no-traffic \
  --tag=next \
  --description="$DESCRIPTION" \
  --update-labels="convene-env=${CONVENNE_CLOUD_ENV}" \
  --env-vars-file="$ENV_YAML"

NEXT_URL="$(gcloud run services describe "$SERVICE" \
  --project="$PROJECT_ID" \
  --region="$REGION" \
  --format=json | python3 -c '
import json, sys
d = json.load(sys.stdin)
for t in d.get("status", {}).get("traffic", []):
    if t.get("tag") == "next" and t.get("url"):
        print(t["url"])
        break
')"
if [[ -z "$NEXT_URL" ]]; then
  echo "could not find Cloud Run tag URL for next revision" >&2
  exit 1
fi

echo "==> Smoking tagged revision ${NEXT_URL}"
health="$(curl -sS -o /dev/null -w '%{http_code}' -H 'Content-Type: application/json' "${NEXT_URL}/api/v1/users/health" || true)"
if [[ "$health" != "200" ]]; then
  echo "tagged revision health failed (HTTP ${health}); live traffic stays on the previous revision" >&2
  exit 1
fi

echo "==> Shifting 100% traffic to the new revision"
gcloud run services update-traffic "$SERVICE" \
  --project="$PROJECT_ID" \
  --region="$REGION" \
  --to-latest

URL="$(gcloud run services describe "$SERVICE" \
  --project="$PROJECT_ID" \
  --region="$REGION" \
  --format='value(status.url)')"

echo "==> Deployed ${CONVENNE_CLOUD_ENV}: ${URL}"
echo "Smoke: curl -sS -o /dev/null -w '%{http_code}\\n' \"${URL}/api/v1/users/health\" || true"
