# For building Worker
[group("worker")]
build-worker:
  @go build -o bin/worker ./cmd/worker

# For running worker with HMR
[group("worker")]
workerhot:
  @air -c .air.worker.toml

# For running worker in production
[group("worker")]
worker: build-worker
  @./bin/worker

# For building the dev-only notification sink
[group("worker")]
build-skipnotif:
  @go build -o bin/notification-skip ./cmd/notification-skip

# For running the dev-only notification sink
[group("worker")]
skipnotif env="dev": build-skipnotif
  @APP_ID="convene-{{env}}-notification-skip" ENVIRONMENT="{{env}}" ./bin/notification-skip
