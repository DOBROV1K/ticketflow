FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY cmd ./cmd
COPY config ./config
COPY internal ./internal
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=readonly -trimpath -o /app ./cmd/app

FROM alpine:3.22
WORKDIR /app
COPY --from=builder /app ./server
COPY config.docker.yaml ./config.yaml
COPY internal/pb/swagger/catalog_api/catalog.swagger.json ./swagger.json
ENV configPath=/app/config.yaml swaggerPath=/app/swagger.json
USER 65532:65532
EXPOSE 8080 50051
HEALTHCHECK --interval=5s --timeout=3s --start-period=5s --retries=10 \
    CMD wget -q -O /dev/null http://127.0.0.1:8080/swagger.json || exit 1
ENTRYPOINT ["/app/server"]
