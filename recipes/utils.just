[group("compose")]
pods:
  @podman compose up -d
  @podman compose -f logs.compose.yml up -d
