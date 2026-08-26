# Start the default podman services: DB, Redis, RustFS
[group("compose")]
podup:
  @podman compose up -d

# Stop the default podman services: DB, Redis, RustFS
[group("compose")]
poddown:
  @podman compose up -d

# Start all the services!
[group("compose")]
allpodsup:
  @podman compose up -d
  @podman compose -f docker/compose/logs.compose.yml up -d
  @podman compose -f docker/compose/build.compose.yml up -d
  @podman compose -f docker/compose/traffic.compose.yml up -d
  @podman compose -f docker/compose/bao.compose.yml up -d

# Stop and remove the default Podman Compose services
[group("compose")]
allpodsdown:
  @podman compose down

# Start the logging service stack in the background
[group("compose")]
logs:
  @podman compose -f docker/compose/logs.compose.yml up -d

# Start the Jenkins and SonatypeNexus build servers
[group("compose")]
ci:
  @podman compose -f docker/compose/build.compose.yml up -d

# Start the Traefik server
[group("compose")]
traefic:
  @podman compose -f docker/compose/traefic.compose.yml up -d

# Start the OpenBao service
[group("compose")]
bao:
  @podman compose -f docker/compose/bao.compose.yml up -d
