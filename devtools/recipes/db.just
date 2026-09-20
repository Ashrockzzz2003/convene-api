# For creating a migration from the desired schema.
# Requires Ariga Atlas on PATH (not MongoDB Atlas CLI). Install:
#   curl -sSfL https://release.ariga.io/atlas/atlas-darwin-arm64-latest -o ~/.local/bin/atlas && chmod +x ~/.local/bin/atlas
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
