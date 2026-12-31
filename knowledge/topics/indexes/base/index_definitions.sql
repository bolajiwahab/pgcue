WITH indexes AS (
    SELECT n.nspname AS schema_name
         , t.relname AS table_name
         , c.relname AS index_name
         , c.oid
         , am.amname AS access_method
         , h.inhparent AS parent_index_oid
         , i.indrelid
         , i.indnkeyatts
         , i.indnatts
         , d.key_definitions
         -- Slice the zero-based vectors into one-based key arrays.
         , (i.indclass::oid[])[0:i.indnkeyatts - 1] AS key_opclasses
         , (i.indcollation::oid[])[0:i.indnkeyatts - 1] AS key_collations
         , (i.indoption::smallint[])[0:i.indnkeyatts - 1] AS key_sort_options
         , d.key_opclass_parameters
         , d.include_columns
         , i.indkey::smallint[] AS stored_columns
         , pg_catalog.pg_get_expr(i.indpred, i.indrelid) AS predicate
         , i.indisunique
         -- indnullsnotdistinct was added in PostgreSQL 15.
         , (pg_catalog.to_jsonb(i)->>'indnullsnotdistinct')::boolean AS nulls_not_distinct
         , i.indimmediate
         , con.conname AS constraint_name
         , con.conexclop AS exclusion_operators
         , ARRAY(SELECT opt FROM pg_catalog.unnest(c.reloptions) AS opt ORDER BY opt) AS reloptions
      FROM pg_catalog.pg_namespace AS n
      JOIN pg_catalog.pg_class AS t
        ON t.relnamespace = n.oid
      JOIN pg_catalog.pg_index AS i
        ON i.indrelid = t.oid
      JOIN pg_catalog.pg_class AS c
        ON c.oid = i.indexrelid
      JOIN pg_catalog.pg_am AS am
        ON am.oid = c.relam
      LEFT JOIN pg_catalog.pg_inherits AS h
        ON h.inhrelid = c.oid
      LEFT JOIN pg_catalog.pg_constraint AS con
        ON con.conindid = c.oid
       AND con.conrelid = t.oid
       AND con.contype IN ('p', 'u', 'x')
     CROSS JOIN LATERAL (
         SELECT pg_catalog.array_agg(pg_catalog.pg_get_indexdef(c.oid, a.attnum, false) ORDER BY a.attnum)
                    FILTER (WHERE a.attnum <= i.indnkeyatts) AS key_definitions
              , pg_catalog.array_agg(a.attoptions::text ORDER BY a.attnum)
                    FILTER (WHERE a.attnum <= i.indnkeyatts) AS key_opclass_parameters
              , pg_catalog.array_agg(i.indkey[a.attnum - 1] ORDER BY i.indkey[a.attnum - 1])
                    FILTER (WHERE a.attnum > i.indnkeyatts) AS include_columns
           FROM pg_catalog.pg_attribute AS a
          WHERE a.attrelid = c.oid
            AND a.attnum > 0
     ) AS d
     WHERE c.relkind IN ('i', 'I')
       AND i.indisvalid
       AND n.nspname != 'information_schema'
       AND n.nspname !~ '^pg_'
)
