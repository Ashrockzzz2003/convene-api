# For building API
[group("api")]
build-api:
  @go build -o bin/api ./cmd/api

# For running API server with HMR
[group("api")]
apihot:
  @air -c .air.api.toml

# For running API server in production
[group("api")]
api env="prod": build-api
  @APP_ID="convene-dev-api" ENVIRONMENT="{{env}}" ./bin/api
