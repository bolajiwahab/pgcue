# pgcue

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

pgcue is PostgreSQL operational checks and guidance, ready to run. It bundles a curated catalogue of read-only checks, explains when to use each one and how to read its results, and walks through common investigations, without installing anything in your database.

Read the [documentation](https://bolajiwahab.github.io/pgcue) to install, connect and run checks.

## What it provides

- Read-only checks for activity, databases, locks, statements, tables, indexes, vacuum, progress, replication, WAL, I/O, and storage.
- Guided investigations for common symptoms such as a slow database, blocked requests, or replication delay.
- Documentation for every check, topic, and investigation, available offline.
- Read-only sessions: pgcue never writes to, installs into, or changes your database.
- SQL matched to your PostgreSQL version and installed extensions, such as `pg_stat_statements`.
- Table and JSON output, and watch mode for repeated snapshots.
- An interactive browser and shell completion for Bash, Zsh, and Fish.
- PostgreSQL 14 and newer.

## Installation

Download an archive for Linux, macOS, or Windows from [GitHub Releases](https://github.com/bolajiwahab/pgcue/releases), or build from source with Go 1.27 or later:

```sh
git clone https://github.com/bolajiwahab/pgcue.git
cd pgcue
go build ./cmd/pgcue
```

## Quick start

pgcue connects using the standard PostgreSQL environment variables and service files, or an explicit `--dsn`:

```sh
export PGSERVICE=orders-production

pgcue doctor                          # check connectivity, permissions, and extensions
pgcue list --available                # list checks this server can run
pgcue run locks.blocking              # run a check
pgcue run storage-growth              # run every step of an investigation
pgcue investigate slow-database       # walk through an investigation
pgcue                                 # browse interactively
```

Set `sslmode=verify-full` in the connection string or service file, or `PGSSLMODE=verify-full`, when connecting over an untrusted network.

## Commands

| Command | Purpose |
| --- | --- |
| `pgcue` | Browse topics, checks, and investigations interactively. |
| `run <check\|investigation>` | Run a check, or every step of an investigation, without prompts. |
| `investigate [id]` | List investigations or work through one step by step. |
| `list [--available]` | List checks, optionally marking those the connected server can run. |
| `find <terms...>` | Search checks, topics, and investigations. |
| `describe <id>` | Show documentation for a check, topic, or investigation. |
| `topic [topic]` | List topics or explain one. |
| `sql <check>` | Show the SQL a check can run. |
| `doctor` | Check connectivity, permissions, and extensions. |
| `completion <shell>` | Generate shell completion for `bash`, `zsh`, or `fish`. |

Run `pgcue help` for every command and option, and `pgcue describe <check>` for a check's parameters.

## Options

| Option | Applies to | Purpose |
| --- | --- | --- |
| `--dsn <dsn>` | `pgcue`, `run`, `investigate`, `list --available`, `doctor` | Connection string; overrides the environment. |
| `--timeout <duration>` | `pgcue`, `run`, `investigate`, `list --available`, `doctor` | Limit for each database operation. Defaults to `30s`, or `pgcue_TIMEOUT`; `0` disables it. The server's `statement_timeout` still applies. |
| `--output <format>` | `run` | `table` (default) or `json`. |
| `--watch <interval>` | `run` | Rerun at this interval until interrupted. |
| `--count <n>` | `run --watch` | Stop after this many runs. |

Durations, for options and check parameters alike, are seconds (`30`), Go durations (`1m30s`), or intervals (`2 hours`).

JSON output is one compact document per run, failed runs included, so `--watch` produces one line per run. A check's document has `captured_at`, `check`, and `status` (`succeeded`, `failed`, or `unavailable`), with `columns` and `rows` when it succeeded or `error` when it did not. An investigation's document has `captured_at`, `investigation`, and a `results` entry like that for each step, or an `error` when it could not connect. A failed run exits with status 1. An investigation runs every step even when some fail, and its unavailable steps do not count as failures. To produce CSV, convert with `jq`:

```sh
pgcue run activity.connections --output json \
  | jq -r '.columns as $cols | $cols, (.rows[] | [.[$cols[]]]) | @csv'
```

Checks that read other sessions' activity need the `pg_monitor` role to see everything; pgcue warns when results may be incomplete. Set `NO_COLOR` to turn off colored output.

## Contributing

Use [GitHub issues](https://github.com/bolajiwahab/pgcue/issues) for bugs, features, and questions.

## License

MIT
