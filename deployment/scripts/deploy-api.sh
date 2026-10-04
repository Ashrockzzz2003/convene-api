#!/usr/bin/env bash
# Manual deploy of convene-api to GCP Cloud Run.
# Usage:
#   cp deployment/env.prod.example .env.prod   # fill secrets + PROJECT_ID
#   ./deployment/scripts/deploy-api.sh
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

ENV_FILE="${ENV_FILE:-$ROOT/.env.prod}"
if [[ -f "$ENV_FILE" ]]; then
  set -a
  # shellcheck disable=SC1090
  source "$ENV_FILE"
  set +a
fi

: "${PROJECT_ID:?PROJECT_ID is required (set in .env.prod)}"
REGION="${REGION:-us-central1}"
SERVICE="${SERVICE:-convene-api}"
REPO="${REPO:-convene}"
IMAGE_TAG="${IMAGE_TAG:-$(git rev-parse --short HEAD 2>/dev/null || echo latest)}"
IMAGE="${REGION}-docker.pkg.dev/${PROJECT_ID}/${REPO}/${SERVICE}:${IMAGE_TAG}"
IMAGE_LATEST="${REGION}-docker.pkg.dev/${PROJECT_ID}/${REPO}/${SERVICE}:latest"

: "${DATABASE_URL:?DATABASE_URL is required (Neon pooled URL)}"
: "${AWS_ENDPOINT_URL_S3:?AWS_ENDPOINT_URL_S3 is required (Neon Object Storage endpoint)}"
: "${AWS_ACCESS_KEY_ID:?AWS_ACCESS_KEY_ID is required}"
: "${AWS_SECRET_ACCESS_KEY:?AWS_SECRET_ACCESS_KEY is required}"
: "${AWS_REGION:?AWS_REGION is required}"
: "${S3_BUCKET:?S3_BUCKET is required}"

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
data = {
    "APP_ID": os.environ.get("APP_ID", "convene-api"),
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

echo "==> Deploying Cloud Run service ${SERVICE}"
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
  --env-vars-file="$ENV_YAML"

URL="$(gcloud run services describe "$SERVICE" \
  --project="$PROJECT_ID" \
  --region="$REGION" \
  --format='value(status.url)')"

echo "==> Deployed: ${URL}"
echo "Smoke: curl -sS -o /dev/null -w '%{http_code}\\n' \"${URL}/api/v1/auth/login\" || true"
