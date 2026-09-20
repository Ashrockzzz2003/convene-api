# Production deployment (GCP Cloud Run + Neon)

Manual deploy only — no CI. Set your GCP project / Neon org in `.env.prod` (see [`env.prod.example`](env.prod.example)). Default region in examples: `us-central1`.

## Architecture

- **API**: Cloud Run service `convene-api`
- **Postgres**: Neon (pooled URL for the app, direct URL for Atlas)
- **Object storage**: Neon Object Storage (S3 path-style; same client as local RustFS)
- **Redis / RabbitMQ**: disabled in [`config/api/config.prod.toml`](../config/api/config.prod.toml)

## One-time setup

### 1. Neon project

```bash
neon auth   # browser login once
neon link --org-id <YOUR_NEON_ORG_ID> --project-name convene --region-id aws-us-east-2 -y
```

Declare a private media bucket (example [`neon.ts`](../neon.ts) at repo root) and apply:

```bash
neon deploy
neon env pull --file .env.prod
```

Ensure `.env.prod` has:

| Variable | Purpose |
| --- | --- |
| `PROJECT_ID` | GCP project id (required by deploy script) |
| `DATABASE_URL` | **Pooled** Neon URL (`-pooler` in host) for Cloud Run |
| `DIRECT_DATABASE_URL` | **Direct** Neon URL for `just migup-prod` |
| `ATLAS_DEV_DATABASE_URL` | Scratch Neon database for Atlas `--dev` |
| `AWS_ENDPOINT_URL_S3` | Neon Object Storage endpoint |
| `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` | Storage credentials |
| `AWS_REGION` | e.g. `us-east-2` |
| `S3_BUCKET` | e.g. `convene-media` |

Template: [`env.prod.example`](env.prod.example). `.env.prod` is gitignored.

Create an Atlas scratch DB on the same branch if needed (Neon console → Databases), then set `ATLAS_DEV_DATABASE_URL`.

### 2. GCP

```bash
gcloud config set project "$PROJECT_ID"
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com
```

Docker must be available for `docker build` / `docker push`.

## Migrate then deploy

```bash
# 1) Schema against DIRECT Neon URL (revisions table in public)
just migup-prod

# 2) Build image, push to Artifact Registry, deploy Cloud Run
just api-deploy
# or: ./deployment/scripts/deploy-api.sh
```

`just migup-prod` uses `atlas migrate apply --revisions-schema public` so Atlas does not clash with a schema named `atlas_schema_revisions` on Neon.

`just api-image` builds a local `convene-api:local` image without pushing.

## Redeploy

Edit code, then:

```bash
just api-deploy
```

Secrets come from `.env.prod`. Change Neon credentials there and redeploy.

## Free-tier knobs

The deploy script uses `--min-instances=0`, `1` CPU, `512Mi` memory, request-based billing defaults. Stay in Tier‑1 regions when possible. Neon Object Storage beta may require `aws-us-east-2` for the Neon project even if Cloud Run is `us-central1`.

## Smoke

After deploy, the script prints the Cloud Run URL. Check logs:

```bash
gcloud run services logs read convene-api --project="$PROJECT_ID" --region=us-central1 --limit=50
```

Prod disables `devutil`; use a real auth/product route for end-to-end checks.
