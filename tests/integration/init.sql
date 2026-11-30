-- The default database deliberately has no optional extensions installed.
CREATE ROLE pgcue_reader LOGIN;
CREATE DATABASE pgcue_extensions;
\connect pgcue_extensions
CREATE SCHEMA monitoring;
CREATE EXTENSION pg_stat_statements WITH SCHEMA monitoring;
GRANT USAGE ON SCHEMA monitoring TO pgcue_reader;
GRANT SELECT ON monitoring.pg_stat_statements TO pgcue_reader;
