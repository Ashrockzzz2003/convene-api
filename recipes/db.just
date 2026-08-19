# For creating new migrations
[group("db")]
newmig name:
    @goose -dir "{{GOOSE_MIGRATION_DIR}}" "{{GOOSE_DRIVER}}" "{{GOOSE_DBSTRING}}" create {{name}} sql

# Incrementally applying migrations by {version} (default=all)
[group("db")]
up version="":
    @if [ -z "{{version}}" ]; then \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" up; \
    else \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" up-to {{version}}; \
    fi

# Removing migrations
[group("db")]
down version="":
    @if [ -z "{{version}}" ]; then \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" down; \
    else \
        goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" down-to {{version}}; \
    fi

# Checking migration status
[group("db")]
migstat:
    @goose -dir "{{GOOSE_MIGRATION_DIR}}" {{GOOSE_DRIVER}} "{{GOOSE_DBSTRING}}" status
