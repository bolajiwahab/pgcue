# **pgcue**

**PostgreSQL operational checks and guidance, ready to run.**
{ .tagline }

[![GitHub Release](https://img.shields.io/github/v/release/bolajiwahab/pgcue)](https://github.com/bolajiwahab/pgcue/releases)
[![Go](https://img.shields.io/github/go-mod/go-version/bolajiwahab/pgcue)](https://github.com/bolajiwahab/pgcue/blob/HEAD/go.mod)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-14%20%7C%2015%20%7C%2016%20%7C%2017%20%7C%2018-4169E1?logo=postgresql&logoColor=white)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![macOS](https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![Windows](https://img.shields.io/badge/Windows-0078D4?logo=windows&logoColor=white)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![Linux](https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![GitHub License](https://img.shields.io/github/license/bolajiwahab/pgcue)](https://github.com/bolajiwahab/pgcue/blob/HEAD/LICENSE)
[![CI](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/ci.yml)
[![Coverage](https://github.com/bolajiwahab/pgcue/raw/coverage-data/coverage.svg)](https://github.com/bolajiwahab/pgcue/tree/coverage-data)
[![CodeQL](https://github.com/bolajiwahab/pgcue/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/github-code-scanning/codeql)
[![Trivy Security Scan](https://github.com/bolajiwahab/pgcue/actions/workflows/trivy.yml/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/trivy.yml)
[![Scan GitHub Actions](https://github.com/bolajiwahab/pgcue/actions/workflows/zizmor.yml/badge.svg)](https://github.com/bolajiwahab/pgcue/actions/workflows/zizmor.yml)

**pgcue** is a catalogue of read-only checks for the questions you ask about a running PostgreSQL server: who is blocking whom, which tables need vacuum, how far a standby lags, or what is filling the disk. Each check explains when to use it and how to read its results, and is safe to run on production.

```sql
$ pgcue run locks.blocking
-[ RECORD 1 ]--------------------------------------------------
blocking_pid     | 109
blocking_user    | billing
blocked_pid      | 117
blocked_user     | checkout
blocked_duration | 00:00:39.093874
blocking_query   | UPDATE orders SET status = 'billed' WHERE id = 42;
```

## Features

- Read-only checks across activity, locks, vacuum, indexes, statements, replication, WAL, storage and more.
- Documentation for every check: when to use it, what to look for, and what each column means.
- Investigations that chain checks for common symptoms, such as blocked requests, connection exhaustion or replication delay.
- SQL for each PostgreSQL version from 14, chosen to match the server.
- Read-only sessions that install nothing in the database.
- Tables for people, JSON for scripts and monitoring, and `--watch` for live views.
- An interactive browser, for when you don't know which check you need.
- A single binary for Linux, macOS and Windows, and a container image.

## Requirements

- PostgreSQL 14 or later.
- A role that can connect. Membership of `pg_monitor` is recommended, so that results are complete.
- Optionally, `pg_stat_statements` and `pg_buffercache`, each needed by some checks.

## Start here

1. [Tutorial](tutorial.md): install pgcue, connect, and find what is holding up slow requests.
2. [Connecting](connecting.md): connection settings, encryption, privileges and optional extensions.
3. [Running checks](running-checks.md): parameters, JSON output and monitoring.
4. [Running investigations](running-investigations.md): step by step or unattended.

## Reference

- [Topics](topics.md): where to look for which problem.
- [Checks](checks/index.md): every check, by topic.
- [Investigations](investigations/index.md): every investigation.
- [Command reference](cli-reference.md): commands, options, environment variables and exit statuses.
- [Contributing](contributing.md): adding a check, testing and releasing.
