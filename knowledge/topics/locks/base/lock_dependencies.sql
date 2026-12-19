-- PostgreSQL's lock conflict table and the lock tag match determine which grants block a wait.
-- https://wiki.postgresql.org/wiki/Lock_dependency_information
-- https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-TABLES
WITH RECURSIVE lock_modes(mode, rank, conflicts) AS (
    VALUES ('AccessShareLock', 1, ARRAY['AccessExclusiveLock'])
         , ('RowShareLock', 2, ARRAY['ExclusiveLock', 'AccessExclusiveLock'])
         , ('RowExclusiveLock', 3, ARRAY['ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ShareUpdateExclusiveLock', 4, ARRAY['ShareUpdateExclusiveLock', 'ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ShareLock', 5, ARRAY['RowExclusiveLock', 'ShareUpdateExclusiveLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ShareRowExclusiveLock', 6, ARRAY['RowExclusiveLock', 'ShareUpdateExclusiveLock', 'ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('ExclusiveLock', 7, ARRAY['RowShareLock', 'RowExclusiveLock', 'ShareUpdateExclusiveLock', 'ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
         , ('AccessExclusiveLock', 8, ARRAY['AccessShareLock', 'RowShareLock', 'RowExclusiveLock', 'ShareUpdateExclusiveLock', 'ShareLock', 'ShareRowExclusiveLock', 'ExclusiveLock', 'AccessExclusiveLock'])
)
, locks AS MATERIALIZED (
    SELECT ROW(
               l.locktype
             , l.database
             , l.relation
             , l.page
             , l.tuple
             , l.virtualxid
             , l.transactionid::text
             , l.classid
             , l.objid
             , l.objsubid
           )::text AS target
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
      -- Predicate locks (SIReadLock) are absent from lock_modes, so this join drops them. They
      -- are always granted and never block a request.
      JOIN lock_modes AS m
        ON m.mode = l.mode
      LEFT JOIN pg_catalog.pg_stat_activity AS a
        ON a.pid = l.pid
      -- Fast-path locks block nobody. A session takes one only for a weak relation mode, and
      -- every mode that conflicts with those is strong enough to make PostgreSQL move the
      -- fast-path entries into the main lock table before the request starts waiting, so a
      -- grant that holds anyone up is always visible here with fastpath false.
     WHERE NOT l.fastpath
)
, waiters AS (
    SELECT target
         , locktype
         , database
         , relation
         , session_pid
         , mode
         , conflicts
         , waitstart
      FROM locks
     WHERE NOT granted
)
, held_blockers AS MATERIALIZED (
    SELECT DISTINCT ON (w.session_pid, w.target, h.session_pid, blocking_vxid)
           w.session_pid AS waiting_pid
         , h.session_pid AS blocking_pid
         , CASE WHEN h.session_pid = 0
             THEN h.virtualtransaction
           END AS blocking_vxid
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
       AND h.session_pid != w.session_pid
       AND h.mode = ANY(w.conflicts)
     ORDER BY w.session_pid
            , w.target
            , h.session_pid
            , blocking_vxid
            , w.waitstart NULLS LAST
            , h.mode_rank DESC
            , w.mode
)
, held_dependencies AS (
    SELECT session_pid
         , target
         , pg_catalog.min(waitstart) AS earliest_blocked
         , pg_catalog.array_agg(DISTINCT related_pid) AS related_pids
      FROM (
              SELECT blocking_pid AS session_pid
                   , target
                   , waiting_pid AS related_pid
                   , waitstart
                FROM held_blockers
               UNION ALL
              SELECT waiting_pid
                   , target
                   , blocking_pid
                   , NULL::timestamptz
                FROM held_blockers
           ) AS links
     GROUP BY session_pid
            , target
)
-- pg_locks exposes wait start times. An upgrade can queue ahead of a request its session already blocks.
, queue_positions AS (
    SELECT w.target
         , w.locktype
         , w.database
         , w.relation
         , w.session_pid
         , w.mode
         , w.conflicts
         , w.waitstart
         , LEAST(w.waitstart, p.earliest_blocked) AS queue_start
         , COALESCE(p.related_pids, ARRAY[]::integer[]) AS held_dependency_pids
      FROM waiters AS w
      LEFT JOIN held_dependencies AS p
        ON p.session_pid = w.session_pid
       AND p.target = w.target
     WHERE w.waitstart IS NOT NULL
)
-- Upgrades at the same estimated position keep arrival order, ahead of the original waiter.
, ordered_waiters AS MATERIALIZED (
    SELECT w.target
         , w.locktype
         , w.database
         , w.relation
         , w.session_pid
         , w.mode
         , w.conflicts
         , w.waitstart
         , w.queue_start
         , w.held_dependency_pids
         , pg_catalog.row_number() OVER queue_position AS request_id
         , pg_catalog.dense_rank() OVER queue_position AS queue_order
      FROM queue_positions AS w
    -- Predecessor selection relies on request_id increasing with queue_order.
    WINDOW queue_position AS (ORDER BY target, queue_start, (queue_start = waitstart), waitstart)
)
, previous_by_mode AS (
    SELECT w.request_id AS waiter_id
         , pg_catalog.max(w.request_id) FILTER (WHERE w.mode = m.mode) OVER (
               PARTITION BY w.target, m.mode
                   ORDER BY w.queue_order
               RANGE BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING
           ) AS predecessor_id
      FROM ordered_waiters AS w
     CROSS JOIN lock_modes AS m
)
, nearest_by_mode AS MATERIALIZED (
    SELECT p.waiter_id
         , p.predecessor_id
      FROM previous_by_mode AS p
      JOIN ordered_waiters AS w
        ON w.request_id = p.waiter_id
      JOIN ordered_waiters AS q
        ON q.request_id = p.predecessor_id
     WHERE q.session_pid != w.session_pid
       AND q.mode = ANY(w.conflicts)
       AND q.session_pid != ALL(w.held_dependency_pids)
)
-- A predecessor or its predecessor can establish a path that makes another queue link redundant.
, queue_witnesses AS (
    SELECT waiter_id
         , pg_catalog.array_agg(DISTINCT predecessor_id) AS request_ids
      FROM (
              SELECT waiter_id
                   , predecessor_id
                FROM nearest_by_mode
               UNION ALL
              SELECT n.waiter_id, p.predecessor_id
                FROM nearest_by_mode AS n
                JOIN nearest_by_mode AS p
                  ON p.waiter_id = n.predecessor_id
           ) AS witnesses
     GROUP BY waiter_id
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
      FROM ordered_waiters AS w
      LEFT JOIN queue_witnesses AS proof
        ON proof.waiter_id = w.request_id
     CROSS JOIN LATERAL (
             WITH witnesses AS MATERIALIZED (
                 SELECT r.session_pid
                      , r.mode
                      , r.queue_order
                   FROM ordered_waiters AS r
                  WHERE r.request_id = ANY(proof.request_ids)
             )
             SELECT q.session_pid
                  , q.mode
               FROM ordered_waiters AS q
              WHERE q.target = w.target
                AND q.session_pid != w.session_pid
                AND q.mode = ANY(w.conflicts)
                AND q.queue_order < w.queue_order
                AND q.session_pid != ALL(w.held_dependency_pids)
                AND NOT EXISTS (
                      SELECT NULL
                        FROM witnesses AS r
                       WHERE r.queue_order > q.queue_order
                         AND r.mode = ANY(q.conflicts)
                         AND r.session_pid != q.session_pid
                         AND r.session_pid != ALL(q.held_dependency_pids)
                    )
           ) AS ahead
)
, blockers AS (
    SELECT waiting_pid
         , blocking_pid
         , blocking_vxid
         , target
         , locktype
         , database
         , relation
         , requested_mode
         , blocking_mode
         , waitstart
      FROM held_blockers
     UNION ALL
    SELECT waiting_pid
         , blocking_pid
         , blocking_vxid
         , target
         , locktype
         , database
         , relation
         , requested_mode
         , blocking_mode
         , waitstart
      FROM queued_blockers
)
, direct_blockers AS (
    SELECT DISTINCT ON (waiting_pid, blocking_pid, blocking_vxid, target)
           waiting_pid
         , blocking_pid
         , blocking_vxid
         , target
         , locktype
         , database
         , relation
         , requested_mode
         , blocking_mode
         , waitstart
      FROM blockers
     ORDER BY waiting_pid
            , blocking_pid
            , blocking_vxid
            , target
            , waitstart NULLS LAST
            , requested_mode
            , blocking_mode
)
, prepared_transactions AS (
    SELECT l.virtualtransaction
         , p.gid
         , p.prepared
         , p.database
         , p.owner
      FROM locks AS l
      JOIN pg_catalog.pg_prepared_xacts AS p
        ON p.transaction = l.transactionid
     WHERE l.session_pid = 0
       AND l.locktype = 'transactionid'
       AND l.mode = 'ExclusiveLock'
       AND l.granted
)
, blocker_links AS (
    SELECT DISTINCT waiting_pid
         , blocking_pid
         , blocking_vxid
      FROM direct_blockers
)
-- Keep each blocker and affected session pair once, including pairs in cycles.
, reachability AS (
    SELECT blocking_pid
         , blocking_vxid
         , waiting_pid
      FROM blocker_links
     UNION
    SELECT r.blocking_pid
         , r.blocking_vxid
         , e.waiting_pid
      FROM reachability AS r
      JOIN blocker_links AS e
        ON e.blocking_pid = r.waiting_pid
)
, cycles AS (
    SELECT r.blocking_pid AS pid
         , pg_catalog.array_agg(r.waiting_pid ORDER BY r.waiting_pid) AS members
      FROM reachability AS r
      JOIN reachability AS back
        ON back.blocking_pid = r.waiting_pid
       AND back.waiting_pid = r.blocking_pid
     GROUP BY r.blocking_pid
)
, natural_roots AS (
    SELECT DISTINCT e.blocking_pid AS root_pid
         , e.blocking_vxid AS root_vxid
      FROM blocker_links AS e
     WHERE NOT EXISTS (
             SELECT NULL
               FROM blocker_links AS up
              WHERE up.waiting_pid = e.blocking_pid
           )
)
, root_candidates AS (
    SELECT root_pid
         , root_vxid
      FROM natural_roots
     UNION ALL
    SELECT c.pid
         , NULL::text
      FROM cycles AS c
     WHERE NOT EXISTS (
             SELECT NULL
               FROM natural_roots AS n
               JOIN reachability AS r
                 ON r.blocking_pid = n.root_pid
                AND r.blocking_vxid IS NOT DISTINCT FROM n.root_vxid
              WHERE r.waiting_pid = c.pid
           )
)
, roots AS (
    SELECT c.root_pid
         , c.root_vxid
      FROM root_candidates AS c
     WHERE @database::text IS NULL
        OR EXISTS (
             SELECT NULL
               FROM reachability AS r
               JOIN pg_catalog.pg_stat_activity AS a
                 ON a.pid = r.waiting_pid
              WHERE r.blocking_pid = c.root_pid
                AND r.blocking_vxid IS NOT DISTINCT FROM c.root_vxid
                AND a.datname = COALESCE(NULLIF(@database, ''), pg_catalog.current_database())
           )
)
