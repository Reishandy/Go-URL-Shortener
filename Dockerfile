# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

RUN mkdir -p /out/data && \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/api ./cmd/api

FROM alpine:3.23

WORKDIR /app

COPY --from=builder /out/api /app/api
COPY --from=builder --chown=1000:1000 /out/data /app/data

ENV API_ADDR=:4000 \
    API_DB_PATH=/app/data/links.db

EXPOSE 4000

USER 1000:1000

ENTRYPOINT ["/app/api"]
