# Running checks

A check's ID is its topic and name, such as `locks.blocking`. Find one in [Checks](checks/index.md), or with `pgcue list` and `pgcue find`.

## Parameters

Set parameters after the check ID:

```console
$ pgcue run activity.idle_transactions --minimum-duration 30s
$ pgcue run storage.largest_tables --limit NULL
```

`NULL` removes a limit. Checks that report cumulative counters count from the last statistics reset, so compare two runs to see a rate.

## Scripts and monitoring

`--output json` prints one compact document per run, and one line per run with `--watch`:

```json
{"captured_at":"2026-11-22T00:35:04+01:00","check":"locks.blocking","status":"succeeded","columns":["blocking_pid","blocking_user","blocked_pid"],"rows":[{"blocking_pid":138,"blocking_user":"billing","blocked_pid":146}]}
```

`status` is `succeeded`, `failed` or `unavailable`. A succeeded check has `columns` and `rows`, and any other has an `error`. Use the [exit status](cli-reference.md#exit-status) to detect failures.

To produce CSV, convert with `jq`:

```console
$ pgcue run activity.connections --output json \
    | jq -r '.columns as $cols | $cols, (.rows[] | [.[$cols[]]]) | @csv'
```
