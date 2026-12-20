package postgresql

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/nikolayk812/pgc/internal/sql/ast"
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

// Indexes are internal to the catalog: no sqlc output and no error shows
// them (design.md Decision 1), so this test pins what the catalog records.
// The ddl_create_index end-to-end case pins sqlc's generated output for index DDL.

func keys(cols ...string) []catalog.IndexKey {
	out := make([]catalog.IndexKey, len(cols))
	for i, c := range cols {
		out[i] = catalog.IndexKey{Column: c}
	}
	return out
}

type tableIndexes struct {
	schema, table string
	want          []catalog.Index
}

func TestCatalogIndexes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		schema string
		tables []tableIndexes
	}{
		{
			name: "Recorded fields of explicit indexes",
			schema: `CREATE TABLE users (id bigint NOT NULL, email text, name text, deleted_at timestamptz);
CREATE INDEX users_email_name_idx ON users (email, name);
CREATE UNIQUE INDEX users_lower_email_idx ON users (lower(email));
CREATE INDEX users_name_hash ON users USING HASH (name);
CREATE INDEX users_live_idx ON users ((email)) WHERE deleted_at IS NULL;`,
			tables: []tableIndexes{{table: "users", want: []catalog.Index{
				{Name: "users_email_name_idx", Keys: keys("email", "name"), Method: "btree"},
				{Name: "users_lower_email_idx", Keys: keys(""), Unique: true, Method: "btree"},
				{Name: "users_name_hash", Keys: keys("name"), Method: "hash"},
				{Name: "users_live_idx", Keys: keys("email"), Method: "btree", Partial: true},
			}}},
		},
		{
			name: "Chosen names",
			schema: `CREATE TABLE t (id int PRIMARY KEY, a int UNIQUE, b int, CONSTRAINT t_ab_uq UNIQUE (a, b));
CREATE INDEX ON t (a, b);
CREATE INDEX ON t (lower(b::text));`,
			tables: []tableIndexes{{table: "t", want: []catalog.Index{
				{Name: "t_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				{Name: "t_a_key", Keys: keys("a"), Unique: true, Method: "btree"},
				{Name: "t_ab_uq", Keys: keys("a", "b"), Unique: true, Method: "btree"},
				{Name: "t_a_b_idx", Keys: keys("a", "b"), Method: "btree"},
				{Name: "t_expr_idx", Keys: keys(""), Method: "btree"},
			}}},
		},
		{
			name: "Repeated name and unknown table",
			schema: `CREATE TABLE users (id bigint NOT NULL, email text);
CREATE INDEX users_email_idx ON users (email);
CREATE UNIQUE INDEX IF NOT EXISTS users_email_idx ON users (id);
CREATE INDEX audit_at_idx ON audit (at);`,
			tables: []tableIndexes{{table: "users", want: []catalog.Index{
				{Name: "users_email_idx", Keys: keys("email"), Method: "btree"},
			}}},
		},
		{
			name: "Constraint indexes in CREATE TABLE",
			schema: `CREATE TABLE memberships (CONSTRAINT memberships_pk PRIMARY KEY (org_id, user_id), org_id int, user_id int, email text UNIQUE, during tsrange, EXCLUDE USING gist (during WITH &&), CHECK (org_id > 0));
CREATE TYPE person AS (id int, name text);
CREATE TABLE people OF person (PRIMARY KEY (id));`,
			tables: []tableIndexes{
				{table: "memberships", want: []catalog.Index{
					{Name: "memberships_pk", Keys: keys("org_id", "user_id"), Unique: true, Primary: true, Method: "btree"},
					{Name: "memberships_email_key", Keys: keys("email"), Unique: true, Method: "btree"},
				}},
				{table: "people", want: []catalog.Index{
					{Name: "people_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				}},
			},
		},
		{
			name: "Constraints added after the table",
			schema: `CREATE TABLE public.authors (id integer NOT NULL, name text NOT NULL);
ALTER TABLE ONLY public.authors ADD CONSTRAINT authors_pkey PRIMARY KEY (id);
ALTER TABLE authors ADD UNIQUE (name);
CREATE UNIQUE INDEX authors_name_uidx ON authors (name);
ALTER TABLE authors ADD CONSTRAINT authors_name_uq UNIQUE USING INDEX authors_name_uidx;
ALTER TABLE authors ADD CHECK (id > 0);
ALTER TABLE missing ADD PRIMARY KEY (id);`,
			tables: []tableIndexes{{table: "authors", want: []catalog.Index{
				{Name: "authors_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				{Name: "authors_name_key", Keys: keys("name"), Unique: true, Method: "btree"},
				{Name: "authors_name_uidx", Keys: keys("name"), Unique: true, Method: "btree"},
			}}},
		},
		{
			name: "Columns added with constraints",
			schema: `CREATE TABLE users (id bigint NOT NULL, name text);
ALTER TABLE users ADD COLUMN code text PRIMARY KEY;
ALTER TABLE users ADD COLUMN email text UNIQUE;
ALTER TABLE users ADD COLUMN slug text CONSTRAINT users_slug_uq UNIQUE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS name text UNIQUE;
ALTER TABLE users ADD COLUMN plain int;`,
			tables: []tableIndexes{{table: "users", want: []catalog.Index{
				{Name: "users_pkey", Keys: keys("code"), Unique: true, Primary: true, Method: "btree"},
				{Name: "users_email_key", Keys: keys("email"), Unique: true, Method: "btree"},
				{Name: "users_slug_uq", Keys: keys("slug"), Unique: true, Method: "btree"},
			}}},
		},
		{
			name: "Key constraints written on one column",
			schema: `CREATE TABLE t (a int PRIMARY KEY UNIQUE, b int UNIQUE UNIQUE, c int CONSTRAINT x UNIQUE CONSTRAINT y UNIQUE);
CREATE TABLE s (id int CONSTRAINT u UNIQUE PRIMARY KEY);
CREATE TABLE r (id int);
ALTER TABLE r ADD COLUMN e int UNIQUE PRIMARY KEY;`,
			tables: []tableIndexes{
				{table: "t", want: []catalog.Index{
					{Name: "t_pkey", Keys: keys("a"), Unique: true, Primary: true, Method: "btree"},
					{Name: "t_b_key", Keys: keys("b"), Unique: true, Method: "btree"},
					{Name: "x", Keys: keys("c"), Unique: true, Method: "btree"},
				}},
				{table: "s", want: []catalog.Index{{Name: "u", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"}}},
				{table: "r", want: []catalog.Index{{Name: "r_pkey", Keys: keys("e"), Unique: true, Primary: true, Method: "btree"}}},
			},
		},
		{
			// PostgreSQL 16-19 merge a column's PRIMARY KEY and UNIQUE into
			// one index: the primary key wins, and an unnamed winner takes
			// the first constraint name written (sqlc also merges across
			// deferrability; TODO).
			name: "Column added with several key constraints",
			schema: `CREATE TABLE t1 (id int);
ALTER TABLE t1 ADD COLUMN a int UNIQUE PRIMARY KEY;
CREATE TABLE t2 (id int);
ALTER TABLE t2 ADD COLUMN a int PRIMARY KEY UNIQUE;
CREATE TABLE t3 (id int);
ALTER TABLE t3 ADD COLUMN a int UNIQUE UNIQUE;
CREATE TABLE t4 (id int);
ALTER TABLE t4 ADD COLUMN a int CONSTRAINT x UNIQUE CONSTRAINT y UNIQUE;
CREATE TABLE t5 (id int);
ALTER TABLE t5 ADD COLUMN a int CONSTRAINT u UNIQUE PRIMARY KEY;`,
			tables: []tableIndexes{
				{table: "t1", want: []catalog.Index{{Name: "t1_pkey", Keys: keys("a"), Unique: true, Primary: true, Method: "btree"}}},
				{table: "t2", want: []catalog.Index{{Name: "t2_pkey", Keys: keys("a"), Unique: true, Primary: true, Method: "btree"}}},
				{table: "t3", want: []catalog.Index{{Name: "t3_a_key", Keys: keys("a"), Unique: true, Method: "btree"}}},
				{table: "t4", want: []catalog.Index{{Name: "x", Keys: keys("a"), Unique: true, Method: "btree"}}},
				{table: "t5", want: []catalog.Index{{Name: "u", Keys: keys("a"), Unique: true, Primary: true, Method: "btree"}}},
			},
		},
		{
			name: "Dropping indexes",
			schema: `CREATE TABLE users (id int PRIMARY KEY, email text UNIQUE, name text);
CREATE INDEX users_name_idx ON users (name);
CREATE INDEX users_email_name_idx ON users (email, name);
CREATE SCHEMA archive;
CREATE TABLE archive.logs (at timestamptz);
CREATE INDEX logs_at_idx ON archive.logs (at);
DROP INDEX users_name_idx, missing_idx;
DROP INDEX IF EXISTS gone_idx;
DROP INDEX CONCURRENTLY users_email_name_idx;
DROP INDEX users_pkey;
DROP INDEX archive.logs_at_idx;`,
			tables: []tableIndexes{
				{table: "users", want: []catalog.Index{
					{Name: "users_email_key", Keys: keys("email"), Unique: true, Method: "btree"},
				}},
				{schema: "archive", table: "logs"},
			},
		},
		{
			name: "Skipped index DDL",
			schema: `CREATE TABLE users (id int PRIMARY KEY, email text);
CREATE INDEX users_email_idx ON users (email);
ALTER INDEX users_email_idx RENAME TO users_mail_idx;
COMMENT ON INDEX users_email_idx IS 'lookup';
ALTER TABLE users RENAME CONSTRAINT users_pkey TO users_pk;
ALTER TABLE users DROP CONSTRAINT users_pkey;`,
			tables: []tableIndexes{{table: "users", want: []catalog.Index{
				{Name: "users_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				{Name: "users_email_idx", Keys: keys("email"), Method: "btree"},
			}}},
		},
		{
			name: "Drop, rename and move",
			schema: `CREATE TABLE a (id int PRIMARY KEY);
DROP TABLE a;
CREATE TABLE a (id int);
CREATE TABLE users (id int PRIMARY KEY);
ALTER TABLE users RENAME TO accounts;
CREATE SCHEMA archive;
ALTER TABLE accounts SET SCHEMA archive;`,
			tables: []tableIndexes{
				{table: "a"},
				{schema: "archive", table: "accounts", want: []catalog.Index{
					{Name: "users_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				}},
			},
		},
		{
			name: "Renamed key column",
			schema: `CREATE TABLE users (id int PRIMARY KEY, email text UNIQUE);
CREATE INDEX users_email_id_idx ON users (email, id);
ALTER TABLE users RENAME COLUMN email TO mail;`,
			tables: []tableIndexes{{table: "users", want: []catalog.Index{
				{Name: "users_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				{Name: "users_email_key", Keys: keys("mail"), Unique: true, Method: "btree"},
				{Name: "users_email_id_idx", Keys: keys("mail", "id"), Method: "btree"},
			}}},
		},
		{
			name: "Indexes on a dropped column",
			schema: `CREATE TABLE users (id int PRIMARY KEY, email text UNIQUE, name text);
CREATE INDEX users_email_name_idx ON users (email, name);
CREATE INDEX users_name_idx ON users (name);
ALTER TABLE users DROP COLUMN email;`,
			tables: []tableIndexes{{table: "users", want: []catalog.Index{
				{Name: "users_pkey", Keys: keys("id"), Unique: true, Primary: true, Method: "btree"},
				{Name: "users_name_idx", Keys: keys("name"), Method: "btree"},
			}}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stmts, err := NewParser().Parse(strings.NewReader(tc.schema))
			if err != nil {
				t.Fatalf("parse: %s", err)
			}
			c := NewCatalog()
			for _, stmt := range stmts {
				if err := c.Update(stmt, nil); err != nil {
					t.Fatalf("update: %s", err)
				}
			}
			for _, tt := range tc.tables {
				tbl, err := c.GetTable(&ast.TableName{Schema: tt.schema, Name: tt.table})
				if err != nil {
					t.Fatalf("table %s: %s", tt.table, err)
				}
				var got []catalog.Index
				for _, idx := range tbl.Indexes {
					got = append(got, *idx)
				}
				if diff := cmp.Diff(tt.want, got, cmpopts.EquateEmpty()); diff != "" {
					t.Errorf("table %s indexes (-want +got):\n%s", tt.table, diff)
				}
			}
		})
	}
}
