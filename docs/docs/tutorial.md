# Tutorial

Checkout requests on the `orders` database are slower than usual. This tutorial installs pgcue, finds what is holding the requests up, then sets up a check that warns about it next time.

## Install

=== "Linux"

    ```console
    $ curl -LO https://github.com/bolajiwahab/pgcue/releases/download/v0.1.0/pgcue_0.1.0_linux_amd64.tar.gz
    $ curl -LO https://github.com/bolajiwahab/pgcue/releases/download/v0.1.0/checksums.txt
    $ sha256sum --check --ignore-missing checksums.txt
    $ tar -xzf pgcue_0.1.0_linux_amd64.tar.gz
    $ sudo install pgcue /usr/local/bin/
    ```

    On ARM, replace `amd64` with `arm64`.

=== "macOS"

    ```console
    $ curl -LO https://github.com/bolajiwahab/pgcue/releases/download/v0.1.0/pgcue_0.1.0_darwin_arm64.tar.gz
    $ curl -LO https://github.com/bolajiwahab/pgcue/releases/download/v0.1.0/checksums.txt
    $ shasum -a 256 --check --ignore-missing checksums.txt
    $ tar -xzf pgcue_0.1.0_darwin_arm64.tar.gz
    $ sudo install pgcue /usr/local/bin/
    ```

    On Intel Macs, replace `arm64` with `amd64`.

=== "Windows"

    In PowerShell:

    ```powershell
    $base = "https://github.com/bolajiwahab/pgcue/releases/download/v0.1.0"
    Invoke-WebRequest "$base/pgcue_0.1.0_windows_amd64.zip" -OutFile pgcue.zip
    Invoke-WebRequest "$base/checksums.txt" -OutFile checksums.txt
    (Get-FileHash pgcue.zip).Hash; Select-String windows_amd64 checksums.txt
    Expand-Archive pgcue.zip -DestinationPath "$env:LOCALAPPDATA\pgcue"
    ```

    The two hashes must match. Add `%LOCALAPPDATA%\pgcue` to your `PATH`. On ARM, replace `amd64` with `arm64`.

=== "Container image"

    Pass connection settings as environment variables. `--env PGPASSWORD` copies the password from your shell, so it doesn't appear in the command:

    ```console
    $ docker run --rm -it \
        --env PGHOST=db.internal --env PGDATABASE=orders --env PGUSER=monitor --env PGPASSWORD \
        ghcr.io/bolajiwahab/pgcue:0.1.0 doctor
    ```

    Or mount your service and password files:

    ```console
    $ docker run --rm -it \
        --volume "$HOME/.pg_service.conf:/pgcue/pg_service.conf:ro" \
        --volume "$HOME/.pgpass:/pgcue/pgpass:ro" \
        --env PGSERVICEFILE=/pgcue/pg_service.conf --env PGPASSFILE=/pgcue/pgpass \
        --env PGSERVICE=orders-production \
        ghcr.io/bolajiwahab/pgcue:0.1.0 doctor
    ```

    For a server on your own machine, use `PGHOST=host.docker.internal`, adding `--add-host=host.docker.internal:host-gateway` on Linux. To run the rest of this tutorial's commands unchanged, define an alias with your options:

    ```console
    $ alias pgcue='docker run --rm -it --env PGHOST --env PGDATABASE --env PGUSER --env PGPASSWORD ghcr.io/bolajiwahab/pgcue:0.1.0'
    ```

    Drop `-t` when you pipe pgcue's output to another command.

=== "Go"

    ```console
    $ go install github.com/bolajiwahab/pgcue/cmd/pgcue@latest
    ```

    This needs Go 1.27 or later.

To enable shell completion, write the script for your shell to a location it loads on startup:

```console
$ pgcue completion bash > ~/.local/share/bash-completion/completions/pgcue
$ pgcue completion zsh > "${fpath[1]}/_pgcue"
$ pgcue completion fish > ~/.config/fish/completions/pgcue.fish
```

## Connect

pgcue uses the same connection settings as `psql`. Point it at the server and check what it can see:

```console
$ export PGHOST=db.internal PGDATABASE=orders PGUSER=monitor
$ pgcue doctor
PostgreSQL readiness
  ✓ Connected to db.internal:5432/orders
  ✓ Server role: primary
  ✓ PostgreSQL 18 is supported
  ✓ Connected as monitor to database orders
  ✓ Session is read-only
  ✓ Role can read PostgreSQL monitoring views

Optional extensions
  ! pg_buffercache is not installed; unavailable: io.buffer_cache
  ✓ pg_stat_statements 1.12 is supported
```

The `!` line only means one check is unavailable. [Connecting](connecting.md) explains each line.

## Investigate

`blocked-requests` is the investigation for requests that wait or time out:

```console
$ pgcue investigate blocked-requests
Blocked or timing-out requests

Step 1 of 3: Blocked sessions
Check: locks.blocked

Identify the waiting sessions and the sessions blocking them.
Run this check? [r]un, [d]escribe, [s]kip, [b]ack, [q]uit (r):
? Limit [20] (b to go back, q to quit):

-[ RECORD 1 ]--------------------------------------------------
pid             | 117
usename         | checkout
wait_event_type | Lock
duration        | 00:00:39.051676
blocking_pids   | {109}
query           | UPDATE orders SET status = 'paid' WHERE id = 42
-[ RECORD 2 ]--------------------------------------------------
pid             | 124
usename         | checkout
wait_event_type | Lock
duration        | 00:00:38.037216
blocking_pids   | {117}
query           | UPDATE orders SET status = 'shipped' WHERE id = 42

Inspect:
  - Long wait durations and repeated blocking process IDs.
  - Affected application names, users, databases, and queries.
```

Press Enter to run each step and to keep each parameter's default. The waits form a chain: 124 waits for 117, which waits for 109.

Step 2, `locks.blocking`, confirms that session 109, run by `billing`, is at the root. Step 3, `activity.long_transactions`, returns no rows: it only reports transactions open for longer than five minutes by default, and this one is under a minute old.

## Find the cause

Run the idle transaction check directly, with a threshold below the transaction's age:

```console
$ pgcue run activity.idle_transactions --minimum-duration 30s
-[ RECORD 1 ]--------------------------------------------------
pid                 | 109
user_name           | billing
application_name    | billing-worker
duration            | 00:00:41.088557
state               | idle in transaction
query               | UPDATE orders SET status = 'billed' WHERE id = 42;
```

`billing-worker` updated order 42, then left its transaction open without committing. Its row lock holds up every checkout that touches the same order.

!!! warning "pgcue reports, you act"
    pgcue only reads. To release the lock now, end the session yourself, for example with `SELECT pg_terminate_backend(109);` in `psql`. The lasting fix is in `billing-worker`, which should commit or roll back promptly.

Watch the blocking clear:

```console
$ pgcue run locks.blocking --watch 10s
```

## Catch it next time

A scheduler or monitoring system can run the check and act on the result. Treat a check that didn't run as unknown, not as healthy:

```sh
result=$(pgcue run locks.blocking --output json)
if [ $? -ne 0 ] || ! printf '%s\n' "$result" | jq -e '.status == "succeeded"' > /dev/null 2>&1; then
  echo "UNKNOWN: the check did not run: $(printf '%s\n' "$result" | jq -r '.error // "no output"' 2>/dev/null)"
  exit 3
fi
blocked=$(printf '%s\n' "$result" | jq '.rows | length')
if [ "$blocked" -gt 0 ]; then
  echo "CRITICAL: $blocked sessions are blocked"
  exit 2
fi
echo "OK: no sessions are blocked"
```

The exit codes follow the Nagios convention, which most monitoring systems accept.

## Next

- Run `pgcue` with no command to browse topics, checks and investigations from a menu.
- [Running checks](running-checks.md): parameters, JSON output and scripting.
- [Running investigations](running-investigations.md): step by step or unattended.
- [Topics](topics.md): where to look for which problem.
