# Prefer Podman to preserve the existing workflow, then fall back to Docker.
compose_runtime := `if command -v podman >/dev/null 2>&1; then printf podman; elif command -v docker >/dev/null 2>&1; then printf docker; else printf '%s\n' 'Neither podman nor docker is installed or on PATH.' >&2; exit 1; fi`

# Start the default container services: DB, Redis, RustFS
[group("compose")]
podup:
  @{{compose_runtime}} compose up -d

# Stop the default container services: DB, Redis, RustFS
[group("compose")]
poddown:
  @{{compose_runtime}} compose down

# Start all the services!
[group("compose")]
allpodsup:
  @{{compose_runtime}} compose up -d
  @{{compose_runtime}} compose -f docker/compose/logs.compose.yml up -d
  @{{compose_runtime}} compose -f docker/compose/build.compose.yml up -d
  @{{compose_runtime}} compose -f docker/compose/traffic.compose.yml up -d
  @{{compose_runtime}} compose -f docker/compose/bao.compose.yml up -d

# Stop and remove the default Compose services
[group("compose")]
allpodsdown:
  @{{compose_runtime}} compose down

# Start the logging service stack in the background
[group("compose")]
logs:
  @{{compose_runtime}} compose -f docker/compose/logs.compose.yml up -d

# Start the Jenkins and SonatypeNexus build servers
[group("compose")]
ci:
  @{{compose_runtime}} compose -f docker/compose/build.compose.yml up -d

# Start the Traefik server
[group("compose")]
traefic:
  @{{compose_runtime}} compose -f docker/compose/traefic.compose.yml up -d

# Start the OpenBao service
[group("compose")]
bao:
  @{{compose_runtime}} compose -f docker/compose/bao.compose.yml up -d
