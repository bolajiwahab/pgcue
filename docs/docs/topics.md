# Topics

Checks are grouped by topic. `pgcue describe <topic>` explains a topic, and each topic below links to its [checks](checks/index.md).

| Topic | Look here when |
| --- | --- |
| [`activity`](checks/index.md#activity) | Connections run out, or a long or idle transaction holds locks and delays vacuum. |
| [`databases`](checks/index.md#databases) | You need to know which database a workload, deadlock or conflict comes from. |
| [`indexes`](checks/index.md#indexes) | An index may be unused, invalid or a copy of another. |
| [`io`](checks/index.md#io) | Disk reads or writes are high, or you want to know how much is served from cache. |
| [`locks`](checks/index.md#locks) | Requests wait, hang or time out. |
| [`progress`](checks/index.md#progress) | You want to know how far a vacuum, index build, copy or backup has got. |
| [`replication`](checks/index.md#replication) | A standby or subscriber falls behind, or a slot holds WAL. |
| [`statements`](checks/index.md#statements) | You need the queries that cost the most, overall or per call. |
| [`storage`](checks/index.md#storage) | Disk usage grows and you need to find what is taking it. |
| [`tables`](checks/index.md#tables) | You want to connect a workload pattern to specific tables. |
| [`vacuum`](checks/index.md#vacuum) | Tables bloat, autovacuum falls behind, or transaction ID wraparound gets close. |
| [`wal`](checks/index.md#wal) | WAL fills the disk, archiving fails, or checkpoints happen too often. |
