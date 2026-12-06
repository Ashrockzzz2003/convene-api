# syntax=docker/dockerfile:1

FROM golang:1.27-bookworm AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=build /out/api /app/api
COPY config/ /app/config/

ENV APP_ID=convene-api \
    ENVIRONMENT=prod \
    CONFIG_PATH=/app/config/api/config.prod.toml \
    PORT=8080

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]
