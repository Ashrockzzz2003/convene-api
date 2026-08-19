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
