# Contributing

Thank you for your interest in contributing to pgcue!.
Contributions are welcome, whether they are bug reports, feature requests, code improvements, documentation updates, or new features. Contributions are welcome in form of Pull Requests. This guide will help you get started with the contributing process.

For significant changes, such as new checks, please consider creating an [issue](https://github.com/bolajiwahab/pgcue/issues) to outline your proposed feature for discussion.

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

A check is one YAML file, and its path sets its ID. Use the bundled [`activity.idle_transactions`](checks/activity/idle_transactions.md) check in `knowledge/topics/activity/checks/idle_transactions.yaml` as a model for a new check.

```yaml
---
name: Idle transactions
description: Ranks sessions by how long they have been idle in a transaction.
requires_monitor: true
result: current
guidance:
  use_when:
    - Vacuum cannot remove old row versions or tables are accumulating dead tuples.
    - Applications may be leaving transactions open between requests.
  inspect:
    - Applications or users with sessions that have been idle the longest.
  related:
    - activity.long_transactions
columns:
  - name: pid
    description: PostgreSQL backend process ID.
  - name: database_name
    description: Database to which the session is connected.
  - name: application_name
    description: Client-supplied application name.
  - name: user_name
    description: Connected PostgreSQL role.
  - name: client_address
    description: Client IP address of the connection.
  - name: idle_since
    description: Time at which the session entered its current idle state.
  - name: idle_duration
    description: Time elapsed in the current idle state.
  - name: idle_duration_ms
    description: Time elapsed in the current idle state in milliseconds.
  - name: state
    description: Whether the session is idle in a transaction or an aborted transaction.
  - name: query
    description: Most recently observed statement in the session.
parameters:
  minimum_duration:
    type: duration
    default: 5m
    description: Minimum time the session must have spent in its current idle state.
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
           , datname AS database_name
           , CASE WHEN application_name = ''
               THEN 'NOT_SET'
               ELSE application_name
             END AS application_name
           , usename AS user_name
           , client_addr AS client_address
           , state_change AS idle_since
           , pg_catalog.statement_timestamp() - state_change AS idle_duration
           , (EXTRACT(EPOCH FROM (pg_catalog.statement_timestamp() - state_change)) * 1000)::bigint
             AS idle_duration_ms
           , state
           , query
        FROM pg_catalog.pg_stat_activity
       WHERE state IN ('idle in transaction', 'idle in transaction (aborted)')
         AND pg_catalog.statement_timestamp() - state_change >= @minimum_duration::interval
       ORDER BY idle_duration_ms DESC
       LIMIT @limit;
```

| Field | Meaning |
| --- | --- |
| `requires_monitor` | The check may return incomplete results or fail with a permission error, so pgcue warns when monitoring privileges are limited. |
| `result` | `current` for a state at the moment of the run, `cumulative` for counters since the last statistics reset. |
| `guidance` | What `describe` shows: when to use the check, what to inspect, and related checks. |
| `columns` | Each result column's `name` and `description`, listed in the order the SQL returns them. |
| `parameters` | Each parameter's `type` (`string`, `integer`, `boolean` or `duration`), `default`, and optionally `minimum`, `nullable` or `required`. Declare them in the order they should appear. The SQL refers to each as `@name`. |
| `sql` | One or more variants, each with the minimum PostgreSQL or extension version it `requires`. |

### Version variants

When a catalog view changes between PostgreSQL or extension versions, add SQL variants that return the same columns in the same order. pgcue runs the most specific variant the server satisfies. [`statements.top`](checks/statements/top.md) has variants for different versions of `pg_stat_statements`.

Each variant must produce a complete SQL statement. Use `base` to name a `.sql` file in `knowledge/topics/<topic>/base/`. The loader places it before `statement`. Include any required SQL separators in `statement`, such as a leading comma to continue a `WITH` clause; a base file never anticipates how it is used. [`locks.root_blockers`](checks/locks/root_blockers.md) and [`locks.blocking_tree`](checks/locks/blocking_tree.md) share their lock dependency graph this way. `make test-integration` runs the variants selected by the PostgreSQL and extension versions in the test environment.

### Validate

```sh
make test-unit                              # loads and validates every check
PG_MAJOR_VERSION=18 make test-integration   # runs checks against PostgreSQL 18
go run ./cmd/pgcue describe activity.idle_transactions
make docs                                   # regenerates the catalogue pages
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
| `make check-coverage` | Measures integration test coverage and applies the exclusions and thresholds in `.testcoverage.yml`. |
| `make tidy` | Tidies `go.mod` and `go.sum`. |
| `make docs` | Regenerates the catalogue pages and command help. CI fails when they are out of date. |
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
