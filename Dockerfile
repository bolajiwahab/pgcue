# Alpine removes old package versions, so pinned apk versions break rebuilds.
# hadolint global ignore=DL3018

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS modules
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

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e AS pgcue
RUN apk add --no-cache --upgrade ca-certificates busybox busybox-binsh ssl_client \
    && addgroup -S -g 10001 pgcue \
    && adduser -S -u 10001 -G pgcue pgcue
COPY --from=build /out/pgcue /usr/local/bin/pgcue
USER 10001:10001
ENTRYPOINT ["pgcue"]
CMD ["--help"]
