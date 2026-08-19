# See the list of commands available
[group("utils")]
help:
  @just --list

# Alternative alias for help command
[group("utils")]
list: help

[group("utils")]
pods:
  @podman compose up -d
  @podman compose -f logs.compose.yml up -d
