-- https://www.postgresql.org/docs/current/routine-vacuuming.html#AUTOVACUUM
WITH table_settings AS (
    SELECT c.oid
         , COALESCE(pn.nspname, cn.nspname) AS schema_name
         , COALESCE(p.relname, c.relname) AS table_name
         , c.relkind = 't' AS toast
         , GREATEST(c.reltuples, 0)::numeric AS estimated_rows
         , s.n_dead_tup AS dead_tuples
         , s.n_ins_since_vacuum AS inserts_since_vacuum
         , s.last_vacuum
         , s.last_autovacuum
         , pg_catalog.current_setting('autovacuum')::boolean
             AND pg_catalog.current_setting('track_counts')::boolean
             AND COALESCE((o.settings->>'autovacuum_enabled')::boolean, true) AS autovacuum_enabled
         , COALESCE(
               (o.settings->>'autovacuum_vacuum_threshold')::numeric
             , pg_catalog.current_setting('autovacuum_vacuum_threshold')::numeric
           ) AS vacuum_base_threshold
         , COALESCE(
               (o.settings->>'autovacuum_vacuum_scale_factor')::numeric
             , pg_catalog.current_setting('autovacuum_vacuum_scale_factor')::numeric
           ) AS vacuum_scale_factor
         , NULLIF(
               COALESCE(
                   (o.settings->>'autovacuum_vacuum_max_threshold')::numeric
                 , pg_catalog.current_setting('autovacuum_vacuum_max_threshold', true)::numeric
               )
             , -1
           ) AS vacuum_max_threshold
         , COALESCE(
               (o.settings->>'autovacuum_vacuum_insert_threshold')::numeric
             , pg_catalog.current_setting('autovacuum_vacuum_insert_threshold')::numeric
           ) AS insert_base_threshold
         , COALESCE(
               (o.settings->>'autovacuum_vacuum_insert_scale_factor')::numeric
             , pg_catalog.current_setting('autovacuum_vacuum_insert_scale_factor')::numeric
           ) AS insert_scale_factor
      FROM pg_catalog.pg_namespace AS cn
      JOIN pg_catalog.pg_class AS c
        ON c.relnamespace = cn.oid
      JOIN pg_catalog.pg_stat_all_tables AS s
        ON s.relid = c.oid
      -- TOAST inherits its table's options when it has none of its own.
      LEFT JOIN pg_catalog.pg_class AS p
        ON c.relkind = 't'
       AND p.reltoastrelid = c.oid
      LEFT JOIN pg_catalog.pg_namespace AS pn
        ON pn.oid = p.relnamespace
      LEFT JOIN LATERAL (
               SELECT pg_catalog.jsonb_object_agg(option_name, option_value) AS settings
                 FROM pg_catalog.pg_options_to_table(COALESCE(c.reloptions, p.reloptions))
           ) AS o
        ON true
     WHERE c.relkind IN ('r', 'm', 't')
       AND c.relpersistence != 't'
)
, table_thresholds AS (
    SELECT oid
         , schema_name
         , table_name
         , toast
         , estimated_rows
         , dead_tuples
         , pg_catalog.floor(
               LEAST(
                   vacuum_base_threshold + (vacuum_scale_factor * estimated_rows)
                 , vacuum_max_threshold
               )
           )::bigint AS dead_tuple_threshold
         , inserts_since_vacuum
         , insert_base_threshold
         , insert_scale_factor
         , autovacuum_enabled
         , last_vacuum
         , last_autovacuum
      FROM table_settings
     WHERE schema_name NOT IN ('pg_catalog', 'information_schema')
       AND schema_name = COALESCE(@schema, schema_name)
       AND table_name = COALESCE(@table, table_name)
)
