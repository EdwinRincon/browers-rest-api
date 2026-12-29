# syntax=docker/dockerfile:1.4

ARG TARGETARCH=amd64
ARG BUILDPLATFORM=linux/amd64

# =========================
# STAGE 1: Builder
# =========================
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN apk add --no-cache git && go mod download && apk del git


# Copy explicitly the source files
# to ensure that the build context is clean and only contains necessary files
COPY cmd/      ./cmd/
COPY api/      ./api/
COPY adapter/  ./adapter/
COPY config/   ./config/
COPY helper/   ./helper/
COPY pkg/      ./pkg/
COPY server/   ./server/
COPY domain/   ./domain/
COPY internal/ ./internal/

# docs/ is not in the repository, but the server package imports it
RUN go run github.com/swaggo/swag/cmd/swag@v1.16.6 init -g server/server.go --output docs


ENV CGO_ENABLED=0
ARG TARGETARCH
RUN GOOS=linux GOARCH="$TARGETARCH" go build -ldflags="-s -w" -o /app/app ./cmd/browersfc && \
    test -f /app/app || exit 1

# =========================
# STAGE 2: Production
# =========================
FROM --platform=$BUILDPLATFORM alpine:3.25

# Render lets only the group 1000 read the secret files
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S -g 1000 appgroup && adduser -S appuser -G appgroup

COPY --from=builder /app/app /usr/local/bin/app

WORKDIR /home/appuser

ENV GIN_MODE=release TZ=UTC

EXPOSE 5050

USER appuser

ENTRYPOINT ["/usr/local/bin/app"]

