# Multi-stage build for all Go services (ops_and_deploy §0.2).
# Build: docker build --build-arg SERVICE=account -t windborne/account:$TAG backend/
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
# Module layer is shared across all SERVICE builds: keep ARG below it so
# changing SERVICE never invalidates the download cache.
# Retried: module proxy access is flaky behind some networks.
RUN go mod download || go mod download || go mod download
COPY . .
ARG SERVICE=gateway
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/${SERVICE}

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/app /app/app
ENTRYPOINT ["/app/app"]
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=5 \
  CMD ["/app/app", "healthcheck"]
