-- PostgreSQL's lock conflict table and the lock tag match determine which grants block a wait.
-- https://wiki.postgresql.org/wiki/Lock_dependency_information
-- https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-TABLES
WITH RECURSIVE lock_modes(mode, rank, conflicts) AS (
    VALUES ('AccessShareLock', 1, ARRAY['AccessExclusiveLock'])
         , ('RowShareLock', 2, ARRAY['ExclusiveLock', 'AccessExclusiveLock'])
         , ('RowExclusiveLock', 3, ARRAY['ShareLock', 'ShareRowExclusiveLock',
                                        'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ShareUpdateExclusiveLock', 4, ARRAY['ShareUpdateExclusiveLock', 'ShareLock',
                                                'ShareRowExclusiveLock', 'ExclusiveLock',
                                                'AccessExclusiveLock'])
         , ('ShareLock', 5, ARRAY['RowExclusiveLock', 'ShareUpdateExclusiveLock',
                                 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ShareRowExclusiveLock', 6, ARRAY['RowExclusiveLock', 'ShareUpdateExclusiveLock',
                                             'ShareLock', 'ShareRowExclusiveLock',
                                             'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ExclusiveLock', 7, ARRAY['RowShareLock', 'RowExclusiveLock', 'ShareUpdateExclusiveLock',
                                     'ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('AccessExclusiveLock', 8, ARRAY['AccessShareLock', 'RowShareLock', 'RowExclusiveLock',
                                           'ShareUpdateExclusiveLock', 'ShareLock', 'ShareRowExclusiveLock',
                                           'ExclusiveLock', 'AccessExclusiveLock'])
)
, locks AS MATERIALIZED (
    SELECT ROW(l.locktype, l.database, l.relation, l.page, l.tuple, l.virtualxid,
               l.transactionid::text, l.classid, l.objid, l.objsubid)::text AS target
         , l.locktype
         , l.database
         , l.relation
         , COALESCE(a.leader_pid, l.pid, 0) AS session_pid
         , l.virtualtransaction
         , l.transactionid
         , l.mode
         , m.rank AS mode_rank
         , m.conflicts
         , l.granted
         , l.waitstart
      FROM pg_catalog.pg_locks AS l
      JOIN lock_modes AS m ON m.mode = l.mode
      LEFT JOIN pg_catalog.pg_stat_activity AS a ON a.pid = l.pid
     WHERE NOT l.fastpath
)
, waiters AS (
    SELECT target, locktype, database, relation, session_pid, mode, conflicts, waitstart
      FROM locks
     WHERE NOT granted
)
, held_blockers AS MATERIALIZED (
    SELECT DISTINCT ON (w.session_pid, w.target, h.session_pid, blocking_vxid)
           w.session_pid AS waiting_pid
         , h.session_pid AS blocking_pid
         , CASE WHEN h.session_pid = 0 THEN h.virtualtransaction END AS blocking_vxid
         , w.target
         , w.locktype
         , w.database
         , w.relation
         , w.mode AS requested_mode
         , h.mode AS blocking_mode
         , w.waitstart
      FROM waiters AS w
      JOIN locks AS h
        ON h.target = w.target
       AND h.granted
       AND h.session_pid <> w.session_pid
       AND h.mode = ANY(w.conflicts)
     ORDER BY w.session_pid, w.target, h.session_pid, blocking_vxid, w.waitstart NULLS LAST,
              h.mode_rank DESC, w.mode
)
, queue_priority AS (
    SELECT blocking_pid AS session_pid, target, pg_catalog.min(waitstart) AS earliest_blocked
      FROM held_blockers
     GROUP BY blocking_pid, target
)
-- pg_locks exposes wait start times. An upgrade can queue ahead of a request its session already blocks.
, queue_positions AS (
    SELECT w.target, w.locktype, w.database, w.relation, w.session_pid, w.mode, w.conflicts, w.waitstart
         , LEAST(w.waitstart, p.earliest_blocked) AS queue_start
      FROM waiters AS w
      LEFT JOIN queue_priority AS p ON p.session_pid = w.session_pid AND p.target = w.target
     WHERE w.waitstart IS NOT NULL
)
, queued_blockers AS (
    SELECT w.session_pid AS waiting_pid
         , ahead.session_pid AS blocking_pid
         , NULL::text AS blocking_vxid
         , w.target
         , w.locktype
         , w.database
         , w.relation
         , w.mode AS requested_mode
         , ahead.mode AS blocking_mode
         , w.waitstart
      FROM queue_positions AS w
     CROSS JOIN LATERAL (
          SELECT q.session_pid, q.mode
            FROM queue_positions AS q
           WHERE q.target = w.target
             AND q.session_pid <> w.session_pid
             AND q.mode = ANY(w.conflicts)
             AND (q.queue_start < w.queue_start
                  OR (q.queue_start = w.queue_start AND q.waitstart > w.waitstart))
             AND NOT EXISTS (
                   SELECT
                     FROM held_blockers AS h
                    WHERE h.waiting_pid = w.session_pid
                      AND h.blocking_pid = q.session_pid
                      AND h.target = w.target
                 )
           ORDER BY q.queue_start DESC, q.waitstart, q.session_pid
           LIMIT 1
     ) AS ahead
)
, blockers AS (
    SELECT waiting_pid, blocking_pid, blocking_vxid, target, locktype, database, relation,
           requested_mode, blocking_mode, waitstart
      FROM held_blockers

    UNION ALL

    SELECT waiting_pid, blocking_pid, blocking_vxid, target, locktype, database, relation,
           requested_mode, blocking_mode, waitstart
      FROM queued_blockers
)
, direct_blockers AS (
    SELECT DISTINCT ON (waiting_pid, blocking_pid, blocking_vxid, target)
           waiting_pid, blocking_pid, blocking_vxid, target, locktype, database, relation,
           requested_mode, blocking_mode, waitstart
      FROM blockers
     ORDER BY waiting_pid, blocking_pid, blocking_vxid, target, waitstart NULLS LAST,
              requested_mode, blocking_mode
)
, prepared_transactions AS (
    SELECT l.virtualtransaction, p.gid, p.prepared, p.database, p.owner
      FROM locks AS l
      JOIN pg_catalog.pg_prepared_xacts AS p ON p.transaction = l.transactionid
     WHERE l.session_pid = 0
       AND l.locktype = 'transactionid'
       AND l.mode = 'ExclusiveLock'
       AND l.granted
)
, blocker_links AS (
    SELECT DISTINCT waiting_pid, blocking_pid, blocking_vxid
      FROM direct_blockers
)
-- Keep each blocker and affected session pair once, including pairs in cycles.
, reachability AS (
    SELECT blocking_pid, blocking_vxid, waiting_pid
      FROM blocker_links

    UNION

    SELECT r.blocking_pid, r.blocking_vxid, e.waiting_pid
      FROM reachability AS r
      JOIN blocker_links AS e ON e.blocking_pid = r.waiting_pid
)
, cycles AS (
    SELECT r.blocking_pid AS pid, pg_catalog.array_agg(r.waiting_pid ORDER BY r.waiting_pid) AS members
      FROM reachability AS r
      JOIN reachability AS back
        ON back.blocking_pid = r.waiting_pid AND back.waiting_pid = r.blocking_pid
     GROUP BY r.blocking_pid
)
, natural_roots AS (
    SELECT DISTINCT e.blocking_pid AS root_pid, e.blocking_vxid AS root_vxid
      FROM blocker_links AS e
     WHERE NOT EXISTS (SELECT FROM blocker_links AS up WHERE up.waiting_pid = e.blocking_pid)
)
, roots AS (
    SELECT root_pid, root_vxid
      FROM natural_roots

    UNION ALL

    SELECT c.pid, NULL::text
      FROM cycles AS c
     WHERE NOT EXISTS (
           SELECT
             FROM natural_roots AS n
             JOIN reachability AS r
               ON r.blocking_pid = n.root_pid AND r.blocking_vxid IS NOT DISTINCT FROM n.root_vxid
            WHERE r.waiting_pid = c.pid
         )
)
-- Visit each session at its nearest level from a root. Direct links supply the tree rows separately.
, levels(root_pid, root_vxid, level, frontier, visited) AS (
    SELECT root_pid, root_vxid, 0, ARRAY[root_pid], ARRAY[root_pid]
      FROM roots

    UNION ALL

    SELECT l.root_pid, l.root_vxid, l.level + 1, next.pids, l.visited || next.pids
      FROM levels AS l
     CROSS JOIN LATERAL (
          SELECT pg_catalog.array_agg(DISTINCT e.waiting_pid) AS pids
            FROM blocker_links AS e
           WHERE e.blocking_pid = ANY(l.frontier)
             AND (e.blocking_pid <> 0 OR e.blocking_vxid IS NOT DISTINCT FROM l.root_vxid)
             AND NOT e.waiting_pid = ANY(l.visited)
     ) AS next
     WHERE next.pids IS NOT NULL
)
, root_levels AS (
    SELECT l.root_pid, l.root_vxid, l.level, f.pid
      FROM levels AS l
     CROSS JOIN pg_catalog.unnest(l.frontier) AS f(pid)
)
