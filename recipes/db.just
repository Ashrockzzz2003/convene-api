# For creating a migration from the desired schema
[group("db")]
newmig name:
    @atlas migrate diff {{name}} --env "{{ATLAS_ENV}}"

# Applying migrations through {version} (default=all)
[group("db")]
migup version="":
    @if [ -z "{{version}}" ]; then \
        atlas migrate apply --env "{{ATLAS_ENV}}"; \
    else \
        atlas migrate apply --env "{{ATLAS_ENV}}" --to-version {{version}}; \
    fi

# Reverting migrations through {version} (default=the latest migration)
[group("db")]
migdown version="":
    @if [ -z "{{version}}" ]; then \
        atlas migrate down --env "{{ATLAS_ENV}}"; \
    else \
        atlas migrate down --env "{{ATLAS_ENV}}" --to-version {{version}}; \
    fi

# Checking migration status
[group("db")]
migstat:
    @atlas migrate status --env "{{ATLAS_ENV}}"
