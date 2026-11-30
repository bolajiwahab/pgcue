# Contributing

Thank you for your interest in contributing to pgcue!.
Contributions are welcome, whether they are bug reports, feature requests, code improvements, documentation updates, or new features. Contributions are welcome in form of Pull Requests. This guide will help you get started with the contributing process.

For significant changes, such as new rules, please consider creating an [issue](https://github.com/bolajiwahab/pgcue/issues) to outline your proposed feature for discussion.

## Development

You need:

- the tool versions in `.tool-versions`: Go, golangci-lint and GoReleaser;
- Docker, for the integration tests;
- [uv](https://docs.astral.sh/uv/), for the pre-commit hooks, the docs and releases.

```sh
git clone https://github.com/bolajiwahab/pgcue.git
cd pgcue
uv run --locked --no-build --only-group dev pre-commit install
make build
```

`pre-commit install` adds the commit hook and the commit message hook.

## Add a check

A check is one YAML file, and its path sets its ID: `knowledge/topics/activity/checks/long_queries.yaml` is `activity.long_queries`.

```yaml
---
name: Long-running queries
description: Shows active statements that have been running for longer than a threshold.
requires_monitor: true
result: current
guidance:
  use_when:
    - Requests are slow and a few statements may be holding them up.
  inspect:
    - Statements running far longer than the application expects.
    - The same query text appearing several times.
  related:
    - activity.long_transactions
columns:
  duration: Time since the statement started.
  pid: Process ID of the session.
  query: Text of the running statement.
  user_name: PostgreSQL role running the statement.
parameters:
  minimum_duration:
    type: duration
    default: 1m
    description: Minimum time a statement must have been running.
  limit:
    type: integer
    minimum: 1
    nullable: true
    default: 20
    description: Maximum number of rows to show. Use NULL for no limit.
sql:
  - requires:
      postgresql: "14"
    statement: |
      SELECT pid
           , usename AS user_name
           , pg_catalog.now() - query_start AS duration
           , query
        FROM pg_catalog.pg_stat_activity
       WHERE state = 'active'
         AND pid <> pg_catalog.pg_backend_pid()
         AND pg_catalog.now() - query_start >= @minimum_duration::interval
       ORDER BY query_start, pid
       LIMIT @limit;
```

| Field | Meaning |
| --- | --- |
| `requires_monitor` | Results are incomplete without `pg_monitor`, so pgcue warns when it runs the check as a role that lacks it. |
| `result` | `current` for a state at the moment of the run, `cumulative` for counters since the last statistics reset. |
| `guidance` | What `describe` shows: when to use the check, what to inspect, and related checks. |
| `columns` | Every column the SQL returns, with its meaning. |
| `parameters` | Each parameter's `type` (`string`, `integer`, `boolean` or `duration`), `default`, and optionally `minimum`, `nullable` or `required`. The SQL refers to it as `@name`. |
| `sql` | One or more variants, each with the minimum PostgreSQL or extension version it `requires`. |

### Version variants

When a catalog view changes between versions, add a variant for each. pgcue runs the most specific variant the server satisfies, and every variant returns the same columns. `tables.tuple_activity` reads a column added in PostgreSQL 16 and returns `NULL` for it on older versions:

```yaml
sql:
  - requires:
      postgresql: "16"
    statement: |
      SELECT ..., n_tup_newpage_upd AS new_page_updates FROM pg_catalog.pg_stat_user_tables ...
  - requires:
      postgresql: "14"
    statement: |
      SELECT ..., NULL::bigint AS new_page_updates FROM pg_catalog.pg_stat_user_tables ...
```

A variant that needs an extension names it instead, such as `pg_stat_statements: "1.8"`.

### Validate

```sh
make test-unit                              # loads and validates every check
PG_MAJOR_VERSION=18 make test-integration   # runs every variant on that version
go run ./cmd/pgcue describe activity.long_queries
make docs                                   # regenerates the check and investigation pages
```

Run the integration tests on the oldest and newest version each variant supports, and commit the regenerated pages with the check. To use the check in an investigation, add it as a step, with its `check` ID and a `reason`, in `knowledge/investigations/<id>.yaml`.

## Build and test

| Command | Does |
| --- | --- |
| `make build` | Builds `./pgcue`. |
| `make fmt` | Formats the Go code. |
| `make lint` | Runs golangci-lint. |
| `make test-unit` | Runs the unit tests. |
| `make test-integration` | Runs every test against PostgreSQL in Docker. Set `PG_MAJOR_VERSION` to choose the version, `14` by default. |
| `make check-coverage` | Measures coverage from the integration tests. Every file must reach 100%. |
| `make tidy` | Tidies `go.mod` and `go.sum`. |
| `make docs` | Regenerates the check and investigation pages and the command help. CI fails when they are out of date. |
| `make docs-serve` | Serves the existing docs locally. |
| `make vulncheck` | Scans the dependencies with govulncheck. |
| `make check` | Runs the formatting check, lint, govulncheck, the pre-commit hooks and the integration tests. |
| `make snapshot` | Builds the release archives locally with GoReleaser. |

## Docs

```sh
make docs-serve
```

The site is served at `http://localhost:8000`.
Run `make docs` after changing the catalogue or CLI help to refresh the generated pages.

## Pull requests

Title pull requests as [Conventional Commits](https://www.conventionalcommits.org/), such as `feat: add a replication check` or `fix(deps): update module x`. The title becomes the commit message, which decides the release notes section and the next version:

| Type | Release notes | Version |
| --- | --- | --- |
| `feat!` | Breaking changes | Minor, until 1.0.0 |
| `feat`, `perf` | Features | Minor for `feat`, patch for `perf` |
| `fix` | Bug fixes | Patch |
| `refactor` | Refactor | Patch |
| `chore`, `build`, `ci`, `docs` | Their own sections | None |

## Releases

```sh
make release-preview   # the next version and changelog, without changing anything
make release           # bump, tag and push from the default branch
```

The pushed tag starts the release workflow, which publishes the archives and the container image.
