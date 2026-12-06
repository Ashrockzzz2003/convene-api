# Handoff: Hosted backend → frontend / mobile

Canonical copy for Android lives at:

`android/convene/.agents/handoffs/hosted-backend.md`

**URL:** the origin printed by `just api-deploy-dev` or `just api-deploy-prod`, plus `/api/v1/`. Do not commit it.  
**Demo:** password `acmamrita` — platform `admin@gmail.com`; per vertical `{slug}.admin@example.com` / `{slug}.member@example.com`  
**Stack:** Cloud Run + Neon Postgres + Neon Object Storage  

Paste kickoff from the Android handoff into a mobile-scoped chat when pointing the app at hosted.
