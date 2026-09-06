env "api" {
  url = getenv("DATABASE_URL")
  dev = getenv("ATLAS_DEV_DATABASE_URL")
  src = "file://db/pgschema"

  migration {
    dir = "file://db/migrations"
  }
}
