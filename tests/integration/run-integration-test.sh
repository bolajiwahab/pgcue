#!/bin/bash

set -euo pipefail

cd -- "$(dirname -- "$0")"

compose_file="compose.yaml"

case "${1:-}" in
"")
    ;;
coverage)
    export PGCUE_TEST_FLAGS="-covermode=atomic -coverpkg=./... -coverprofile=coverage.out"
    ;;
*)
    echo "usage: $0 [coverage]" >&2
    exit 2
    ;;
esac

export COMPOSE_PROJECT_NAME="pgcue-tests-$$"

cleanup() {
    docker compose -f "${compose_file}" down -v --remove-orphans
}

trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

if [[ -z ${PGCUE_TEST_IMAGE_REPOSITORY:-} ]]; then
    docker compose -f "${compose_file}" build tests
fi

docker compose -f "${compose_file}" up \
    --no-build \
    --force-recreate \
    --abort-on-container-exit \
    --exit-code-from tests \
    --remove-orphans tests

if [[ ${1:-} == coverage ]]; then
    docker compose -f "${compose_file}" cp tests:/src/coverage.out ../../coverage.out
fi
