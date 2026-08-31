---
title: Kiran's Wishlist
description: Maximum wishes granted.
---

So, here's a list of things off the top of my head that we need to improve in the backend: 
1. Introduce OpenTelemetry with zerolog to capture logs in SigNoz
2. Introduce roles table and RBAC support within auth tokens
3. ~Migrate from Viper to Koanf and have better configuration setup~
4. ~Migrate from Makefile to Taskfile~
5. Clear out the Issues in the repo
6. ~Introduce `pg_duckdb` for Analytics SQL~
8. Introduce separate compose file for Logging and Telemetry containers
9. Check the possibility of using Dokploy for CI/CD
10. Check the possibility of using Traefik instead of Caddy for containerized deployments
11. Fix mailer issues from Anokha '26
12. Complete Bruno + documentation
13. Change API code structure to use a handler -> service -> data architecture
14. Write better seed by taking Anokha's data dump
15. Change mail templates for OTP
16. Fix error messages  when sending to frontend
17. Add a rate limiter ? 
18. Introduce 2 connection pools - OLAP, OLTP separate 
19. Write more logs at each level with common TraceID
20. ~Add a more generic `config.toml` or `config.yaml`~
21. ~Remove maintainance mode globally and introduce portal wise later with router/v2.~
22. Add "invites" for team events
23. Figure out a better workflow on how to migrate people from one event to another in-case of cancellation / scraping
