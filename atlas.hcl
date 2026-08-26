env "api" {
  url = getenv("DATABASE_URL")
  dev = getenv("ATLAS_DEV_DATABASE_URL")
  src = "file://db/api.sql"

  migration {
    dir = "file://db/migrations"
  }
}
