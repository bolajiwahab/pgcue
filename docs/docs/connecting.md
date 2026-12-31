# Connecting

## Connection settings

pgcue reads the same environment variables, service file and password file as `psql`, so an existing setup works unchanged. `--dsn` overrides them and accepts either form of connection string:

```console
$ pgcue doctor --dsn "postgres://monitor@db.internal:5432/orders?sslmode=verify-full"
$ pgcue doctor --dsn "host=db.internal dbname=orders user=monitor sslmode=verify-full"
```

The server's `statement_timeout` applies alongside `--timeout`.

## Encryption

By default, the connection uses TLS when the server offers it, without verifying the server's certificate. Over an untrusted network, set `sslmode=verify-full` and give the server's CA certificate with `sslrootcert`, or `PGSSLROOTCERT`.

## What pgcue changes in its session

pgcue never writes to the database. Its session sets:

| Setting | Value | Why |
| --- | --- | --- |
| `default_transaction_read_only` | `on` | Every statement runs read-only. |
| `search_path` | `pg_catalog, pg_temp` | Objects in other schemas can't shadow catalog names. |
| `application_name` | `pgcue` | You can recognise its sessions in `pg_stat_activity`. |

## Privileges

Some checks may return incomplete results or fail with a permission error when monitoring privileges are limited. Grant `pg_monitor` to the role that runs pgcue.

```sql
GRANT pg_monitor TO monitor;
```

Use [`privileges.role_memberships`](checks/privileges/role_memberships.md) to review direct role grants.

## Optional extensions

| Extension | Needed by |
| --- | --- |
| `pg_buffercache` | [`io.cached_relations`](checks/io/cached_relations.md) |
| `pg_stat_statements` | [`statements.top`](checks/statements/top.md) |

Create the optional extensions in the database pgcue connects to. `pg_stat_statements` must also be in `shared_preload_libraries`, which needs a restart.

## Server versions

pgcue supports PostgreSQL 14 and later. Where catalog views differ between versions, a check carries SQL for each, and pgcue uses the one that matches the server.
