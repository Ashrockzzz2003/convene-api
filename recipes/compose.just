[group("compose")]
podup:
  @podman compose up -d

[group("compose")]
poddown:
  @podman compose up -d

[group("compose")]
allpodsup:
  @podman compose up -d
  @podman compose -f docker/compose/logs.compose.yml up -d
  @podman compose -f docker/compose/logs.compose.yml up -d
  @podman compose -f docker/compose/build.compose.yml up -d
  @podman compose -f docker/compose/traffic.compose.yml up -d
  @podman compose -f docker/compose/bao.compose.yml up -d

[group("compose")]
allpodsdown:
  @podman compose down

[group("compose")]
logs:
  @podman compose -f docker/compose/logs.compose.yml up -d

[group("compose")]
ci:
  @podman compose -f docker/compose/build.compose.yml up -d

[group("compose")]
traefic:
  @podman compose -f docker/compose/traefic.compose.yml up -d

[group("compose")]
bao:
  @podman compose -f docker/compose/bao.compose.yml up -d
