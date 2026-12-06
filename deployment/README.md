# Deploy

Cloud Run for the API, Neon for Postgres and object storage. No hosts, project ids, or keys live in git. Copy an example env file, fill it locally, and the scripts read those variables.

| | Dev | Prod |
| --- | --- | --- |
| Env file (gitignored) | `.env.dev` | `.env.prod` |
| Migrate | `just migup-dev` | `just migup-prod` |
| Deploy | `just api-deploy-dev` | `just api-deploy-prod` |

`just api-deploy` will not guess an environment. Pick `-dev` or `-prod`.

Templates: [`env.dev.example`](env.dev.example), [`env.prod.example`](env.prod.example).

Redis and RabbitMQ stay off in [`config/api/config.prod.toml`](../config/api/config.prod.toml) when `ENVIRONMENT=prod`, which both Cloud Run services use.

## What you are deploying

- **API**: one Cloud Run service per environment. The name is `SERVICE` in that env file. The script prints the URL after deploy. Keep that URL out of the repo.
- **Postgres**: one Neon project per environment. The app uses the pooled URL. Atlas uses the direct URL.
- **Object storage**: Neon Object Storage on that same project. The API talks to it with the same S3 client as local RustFS.

## One-time setup

### 1. Neon

```bash
neon auth
```

Create one Neon project for dev and another for prod. Pull connection vars into the env file you are filling. `neon env pull` can overwrite keys you already set, so put GCP values back afterward if they disappear.

```bash
neon env pull --project-id <neon-project-id> --file .env.dev   # or .env.prod
```

Then set:

| Variable | Purpose |
| --- | --- |
| `CONVENNE_CLOUD_ENV` | `dev` or `prod`. Required. Becomes the Cloud Run label `convene-env`. |
| `PROJECT_ID` | GCP project id |
| `REGION` | Cloud Run region, for example `us-central1` |
| `SERVICE` | Cloud Run service name you choose |
| `REPO` | Artifact Registry repository name |
| `APP_ID` | Value passed to the process as `APP_ID` |
| `DATABASE_URL` | Pooled Neon URL (host contains `-pooler`) |
| `DIRECT_DATABASE_URL` | Direct Neon URL for `just migup-*` |
| `ATLAS_DEV_DATABASE_URL` | Scratch database on that project for Atlas |
| `AWS_*` / `S3_BUCKET` | Neon Object Storage |
| `ACCOMMODATION_PARTNER_API_KEYS` | Partner API key. Generate one per environment (`openssl rand -hex 32`) |
| `ACM_COMPUTE_DATABASE_URL` | Optional. Pooled read-only URL for registration sync |

Create the Atlas scratch database on the same branch if it does not exist yet.

### 2. GCP

```bash
gcloud config set project "$PROJECT_ID"
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com
```

Docker must be available for build and push.

## Migrate, then deploy

Dev:

```bash
just migup-dev
just api-deploy-dev
```

Prod:

```bash
just migup-prod
just seed-cloud-prod    # first time: platform admin and ACL only
just api-deploy-prod
```

`just migup-*` runs `atlas migrate apply --revisions-schema public` so Atlas does not clash with a schema named `atlas_schema_revisions` on Neon.

`just api-image` builds a local `convene-api:local` image and does not push it.

`just seed-cloud-prod` and `just seed-cloud-dev` create the platform admin and ACL verticals. They do not load demo rooms. `just reset-demo` and `just seed-demo` target dev only and refuse prod.

## Redeploy

```bash
just api-deploy-dev
just api-deploy-prod
```

Scripts:

- [`scripts/deploy-api.sh`](scripts/deploy-api.sh) reads `ENV_FILE` (`.env.dev` or `.env.prod`)
- [`scripts/migup-cloud.sh`](scripts/migup-cloud.sh)
- [`scripts/seed-cloud-bootstrap.sh`](scripts/seed-cloud-bootstrap.sh)

## Size

The deploy script uses `--min-instances=0`, 1 CPU, 512Mi memory, and request-based billing. Tier-1 regions keep Cloud Run on the free-tier map. Neon Object Storage may require the bucket region `aws-us-east-2` even when Cloud Run is somewhere else.

## Smoke

The deploy script prints the service URL. Read logs with the names from your env file:

```bash
gcloud run services logs read "$SERVICE" --project="$PROJECT_ID" --region="$REGION" --limit=50
```

Cloud Run disables `devutil`. Check a real auth or product route.
