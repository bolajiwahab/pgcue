# Alpine removes old package versions, so pinned apk versions break rebuilds.
# hadolint global ignore=DL3018

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.24@sha256:b06f2e2c1335c73a9a528db388690cf5190e2d93d1352bfe962ddd2cfc21b968 AS modules
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify

FROM modules AS test
# Add dependencies for running tests with race detection.
RUN apk add --no-cache gcc musl-dev
COPY cmd/ cmd/
COPY internal/ internal/
COPY knowledge/ knowledge/
# Warm the build cache for go test at container start.
RUN go test -race -run '^$' ./...
CMD ["sh", "-c", "exec go test -race -count=1 -v $PGCUE_TEST_FLAGS ./..."]

FROM modules AS build
COPY cmd/ cmd/
COPY internal/ internal/
COPY knowledge/ knowledge/
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/pgcue \
    ./cmd/pgcue

FROM alpine:3.25.0@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc AS pgcue
RUN apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 pgcue \
    && adduser -S -u 10001 -G pgcue pgcue
COPY --from=build /out/pgcue /usr/local/bin/pgcue
USER 10001:10001
ENTRYPOINT ["pgcue"]
CMD ["--help"]
