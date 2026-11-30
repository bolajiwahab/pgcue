PG_MAJOR_VERSION ?= 14
export PG_MAJOR_VERSION

.PHONY: build fmt fmt-check lint deadcode test-unit test-integration vulncheck tidy tidy-check docs docs-serve docs-check pre-commit coverage check release-check snapshot release release-preview check-coverage

build:
	go build ./cmd/pgcue

fmt:
	golangci-lint fmt

fmt-check:
	golangci-lint fmt --diff

lint:
	golangci-lint run

deadcode:
	@findings=$$(go tool deadcode -test ./...) || exit $$?; \
	if [ -n "$$findings" ]; then \
		printf '%s\n' "$$findings"; \
		exit 1; \
	fi

test-unit:
	go test -short ./...

test-integration:
	./tests/integration/run-integration-test.sh

vulncheck:
	go tool govulncheck ./...

tidy:
	go mod tidy

tidy-check:
	go mod tidy
	git diff --exit-code -- go.mod go.sum

docs:
	go run ./docs

docs-serve:
	uv run --locked --no-build --only-group docs zensical serve --config-file docs/mkdocs.yml

docs-check: docs
	git diff --exit-code -- docs/docs
	test -z "$$(git ls-files --others --exclude-standard -- docs/docs)"

pre-commit:
	SKIP=go-format,go-lint,zizmor uv run --locked --only-group tooling --only-group dev --no-build \
		pre-commit run --show-diff-on-failure --all-files

coverage:
	./tests/integration/run-integration-test.sh coverage
	go tool cover -func=coverage.out

check-coverage: coverage
	go tool go-test-coverage --config=.testcoverage.yml

check: fmt-check lint deadcode vulncheck pre-commit test-integration

release-check:
	goreleaser check

snapshot:
	goreleaser release --snapshot --clean

release:
	./tools/release.sh

release-preview:
	./tools/release_preview.sh
