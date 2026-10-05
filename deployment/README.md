# Cloud deployment (GCP Cloud Run + Neon)

Manual deploy only — no CI. Two environments:

| | Dev (current instance) | Prod |
| --- | --- | --- |
| Env file | `.env.dev` | `.env.prod` |
| Cloud Run service | `convene-api` | `convene-api-prod` |
| URL | unchanged (`*.run.app` of `convene-api`) | new URL after first deploy |
| Neon project | `convene-dev` | `convene-prod` |
| Migrate | `just migup-dev` | `just migup-prod` |
| Deploy | `just api-deploy-dev` | `just api-deploy-prod` |

Cloud Run cannot rename a service without changing its `run.app` URL. Dev keeps the name `convene-api` and is labeled `convene-env=dev`. Prod is `convene-api-prod`, labeled `convene-env=prod`.

`just api-deploy` refuses to guess. Always pick `-dev` or `-prod`.

Templates: [`env.dev.example`](env.dev.example), [`env.prod.example`](env.prod.example). Both env files are gitignored.

Default region in examples: `us-central1`. Redis / RabbitMQ stay disabled in [`config/api/config.prod.toml`](../config/api/config.prod.toml) for **both** Cloud Run services (`ENVIRONMENT=prod`).

## Architecture

- **API**: Cloud Run (`convene-api` dev, `convene-api-prod` prod)
- **Postgres**: separate Neon projects (pooled URL for the app, direct URL for Atlas)
- **Object storage**: Neon Object Storage per project (S3 path-style; same client as local RustFS)

## One-time setup

### 1. Neon

```bash
neon auth   # browser login once
```

Dev is the original `convene` project, renamed `convene-dev`. Prod is a separate project `convene-prod` (empty database, own bucket).

Pull Neon vars without clobbering GCP keys:

```bash
neon env pull --project-id <dev-or-prod-project-id> --file .env.dev   # or .env.prod
```

Then set `DIRECT_DATABASE_URL` from the unpooled URL and `ATLAS_DEV_DATABASE_URL` to the `convene_atlas_dev` database on that project.

Ensure each env file has:

| Variable | Purpose |
| --- | --- |
| `CONVENNE_CLOUD_ENV` | `dev` or `prod` (required; labels Cloud Run) |
| `PROJECT_ID` | GCP project id |
| `SERVICE` | Cloud Run service name |
| `DATABASE_URL` | **Pooled** Neon URL (`-pooler` in host) |
| `DIRECT_DATABASE_URL` | **Direct** Neon URL for `just migup-*` |
| `ATLAS_DEV_DATABASE_URL` | Scratch Neon database for Atlas `--dev` |
| `AWS_*` / `S3_BUCKET` | Neon Object Storage |
| `ACCOMMODATION_PARTNER_API_KEYS` | Partner API (generate per environment) |

Create an Atlas scratch DB on the same branch if needed (`convene_atlas_dev`).

### 2. GCP

```bash
gcloud config set project "$PROJECT_ID"
gcloud services enable run.googleapis.com artifactregistry.googleapis.com cloudbuild.googleapis.com
```

Docker must be available for `docker build` / `docker push`.

## Migrate then deploy

Dev (existing URL):

```bash
just migup-dev
just api-deploy-dev
```

Prod (separate service + database):

```bash
just migup-prod
just seed-cloud-prod    # first time: platform admin + ACL only
just api-deploy-prod
```

`just migup-*` uses `atlas migrate apply --revisions-schema public` so Atlas does not clash with a schema named `atlas_schema_revisions` on Neon.

`just api-image` builds a local `convene-api:local` image without pushing.

`just seed-cloud-prod` / `just seed-cloud-dev` seed `admin@gmail.com` / `acmamrita` and ACL verticals. They do **not** load demo rooms. `just reset-demo` / `just seed-demo` target **dev only** and refuse prod.

## Redeploy

```bash
just api-deploy-dev     # existing convene-api URL
just api-deploy-prod    # convene-api-prod only
```

Scripts:

- [`scripts/deploy-api.sh`](scripts/deploy-api.sh) — `ENV_FILE=.env.dev` or `.env.prod`
- [`scripts/migup-cloud.sh`](scripts/migup-cloud.sh)
- [`scripts/seed-cloud-bootstrap.sh`](scripts/seed-cloud-bootstrap.sh)

## Free-tier knobs

The deploy script uses `--min-instances=0`, `1` CPU, `512Mi` memory, request-based billing defaults. Stay in Tier‑1 regions when possible. Neon Object Storage beta may require `aws-us-east-2` for the Neon project even if Cloud Run is `us-central1`.

## Smoke

After deploy, the script prints the Cloud Run URL. Check logs:

```bash
gcloud run services logs read convene-api --project="$PROJECT_ID" --region=us-central1 --limit=50
gcloud run services logs read convene-api-prod --project="$PROJECT_ID" --region=us-central1 --limit=50
```

Both Cloud Run services disable `devutil`; use a real auth/product route for end-to-end checks.
