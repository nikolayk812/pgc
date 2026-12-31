CREATE TABLE foo (id text not null);

-- pgc's own catalog does not read DO blocks, so it does not know this function.
DO $$ BEGIN CREATE FUNCTION frobnicate(text) RETURNS text LANGUAGE sql AS 'SELECT $1'; END $$;
