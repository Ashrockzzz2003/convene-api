# Loading environment variables 

# --- Variables
GOOSE_MIGRATION_DIR := "internal/db/migrations/"


# --- Database Related Commands
# For creating new migrations
newmig name:
  goose -dir {{GOOSE_MIGRATION_DIR}} create {{name}} sql

up number:
  goose -dir {{GOOSE_MIGRATION_DIR}} up

down number:
  goose -dir {{GOOSE_MIGRATION_DIR}} down



# --- API Related Commands
# For running API server (with hot-reload)
apihot:

# For running API server in production
api:



# --- Worker Related Commands
