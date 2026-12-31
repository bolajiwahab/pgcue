# **pgcue**

**PostgreSQL operational checks and guidance, ready to run.**
{ .tagline }

[![GitHub Release](https://img.shields.io/github/v/release/bolajiwahab/pgcue)](https://github.com/bolajiwahab/pgcue/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/bolajiwahab/pgcue)](https://github.com/bolajiwahab/pgcue/blob/HEAD/go.mod)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14--19-4169E1?logo=postgresql&logoColor=white)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![macOS](https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![Windows](https://img.shields.io/badge/Windows-0078D4?logo=windows&logoColor=white)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![Linux](https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![GitHub License](https://img.shields.io/github/license/bolajiwahab/pgcue)](https://github.com/bolajiwahab/pgcue/blob/HEAD/LICENSE)
[![CI](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![Coverage](https://github.com/bolajiwahab/pgcue/raw/coverage-data/coverage.svg)](https://github.com/bolajiwahab/pgcue/tree/coverage-data)
[![CodeQL](https://github.com/bolajiwahab/pgcue/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/github-code-scanning/codeql)
[![Trivy Security Scan](https://github.com/bolajiwahab/pgcue/actions/workflows/trivy.yml/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/trivy.yml)
[![Scan GitHub Actions](https://github.com/bolajiwahab/pgcue/actions/workflows/zizmor.yml/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/zizmor.yml)

**pgcue** bundles read-only checks for a running PostgreSQL server. Find which applications consume connections, which sessions are blocking requests, which tables need vacuum, how far replicas are behind, and what is filling the disk. Each check explains when to use it and how to read its results.

For example, when checkout requests are timing out, find the root blockers holding up traffic.

```sql
$ pgcue run locks.root_blockers
-[ RECORD 1 ]---------------------------------------------------------------------------
root_pid             | 109
root_prepared_gid    | NULL
cycle_pids           | NULL
blocked_sessions     | 2
blocked_applications | {checkout}
blocked_pids         | {117,118}
lock_targets         | {public.orders}
state                | idle in transaction
state_age            | 00:00:39.093874
state_age_ms         | 39094
transaction_age      | 00:00:41.123456
transaction_age_ms   | 41123
database_name        | orders
application_name     | migration
user_name            | deploy
client_address       | 10.0.2.14
query                | ALTER TABLE orders ADD COLUMN invoice_ref text;
```

In this example, a migration session has been idle in a transaction for 39 seconds and is blocking two checkout sessions.
Use [`locks.blocking_tree`](checks/locks/blocking_tree.md) to see the full chain.

## Features

- Read-only checks for activity, locks, statements, vacuum, planner statistics, replication, storage, and WAL.
- Documentation for every check: when to use it, what to look for, and what each column means.
- A guided investigation that shows which applications and transactions are occupying connections.
- SQL for each PostgreSQL version from 14, chosen to match the server.
- Read-only sessions that install nothing in the database.
- Tables for people, JSON for scripts and monitoring, and `--watch` for live views.
- An interactive browser, for when you don't know which check you need.
- A single binary for Linux, macOS and Windows, and a container image.

## Requirements

- PostgreSQL 14 or later.
- A role that can connect. Membership of `pg_monitor` is recommended, so that results are complete.
- Optionally, `pg_stat_statements` for [`statements.top`](checks/statements/top.md) and `pg_buffercache` for [`io.cached_relations`](checks/io/cached_relations.md).

## Start here

1. [Tutorial](tutorial.md): install pgcue, connect, and investigate common symptoms.
2. [Connecting](connecting.md): connection settings, encryption, privileges and optional extensions.
3. [Running checks](running-checks.md): parameters, JSON output and monitoring.
4. [Running investigations](running-investigations.md): step by step or unattended.

## Reference

- [Topics](topics/index.md): where to look for which problem.
- [Checks](checks/index.md): every check, by topic.
- [Investigations](investigations/index.md): every investigation.
- [Command reference](cli-reference.md): commands, options, environment variables and exit statuses.
- [Contributing](contributing.md): adding a check, testing and releasing.
