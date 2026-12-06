set dotenv-filename := ".env"
set dotenv-load := true

ATLAS_ENV := "api"

import 'devtools/recipes/compose.just'
import 'devtools/recipes/db.just'
import 'devtools/recipes/api.just'
import 'devtools/recipes/worker.just'
import 'devtools/recipes/gen.just'

# See the list of commands available
[group("utils")]
help:
  @just --list

# Alternative alias for help command
[group("utils")]
list: help
