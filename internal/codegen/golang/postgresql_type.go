package golang

import (
	"fmt"
	"log"
	"strings"

	"github.com/nikolayk812/pgc/internal/codegen/golang/opts"
	"github.com/nikolayk812/pgc/internal/codegen/sdk"
	"github.com/nikolayk812/pgc/internal/debug"
	"github.com/nikolayk812/pgc/internal/plugin"
)

func parseIdentifierString(name string) (*plugin.Identifier, error) {
	parts := strings.Split(name, ".")
	switch len(parts) {
	case 1:
		return &plugin.Identifier{
			Name: parts[0],
		}, nil
	case 2:
		return &plugin.Identifier{
			Schema: parts[0],
			Name:   parts[1],
		}, nil
	case 3:
		return &plugin.Identifier{
			Catalog: parts[0],
			Schema:  parts[1],
			Name:    parts[2],
		}, nil
	default:
		return nil, fmt.Errorf("invalid name: %s", name)
	}
}

func postgresType(req *plugin.GenerateRequest, options *opts.Options, col *plugin.Column) string {
	columnType := sdk.DataType(col.Type)
	notNull := col.NotNull || col.IsArray
	emitPointersForNull := options.EmitPointersForNullTypes
	emitPointersForNullEnums := emitPointersForNull
	if options.EmitPointersForNullEnumTypes != nil {
		emitPointersForNullEnums = *options.EmitPointersForNullEnumTypes
	}

	switch columnType {
	case "serial", "serial4", "pg_catalog.serial4":
		if notNull {
			return "int32"
		}
		if emitPointersForNull {
			return "*int32"
		}
		return "pgtype.Int4"

	case "bigserial", "serial8", "pg_catalog.serial8":
		if notNull {
			return "int64"
		}
		if emitPointersForNull {
			return "*int64"
		}
		return "pgtype.Int8"

	case "smallserial", "serial2", "pg_catalog.serial2":
		if notNull {
			return "int16"
		}
		if emitPointersForNull {
			return "*int16"
		}
		return "pgtype.Int2"

	case "integer", "int", "int4", "pg_catalog.int4":
		if notNull {
			return "int32"
		}
		if emitPointersForNull {
			return "*int32"
		}
		return "pgtype.Int4"

	case "bigint", "int8", "pg_catalog.int8":
		if notNull {
			return "int64"
		}
		if emitPointersForNull {
			return "*int64"
		}
		return "pgtype.Int8"

	case "smallint", "int2", "pg_catalog.int2":
		if notNull {
			return "int16"
		}
		if emitPointersForNull {
			return "*int16"
		}
		return "pgtype.Int2"

	case "float", "double precision", "float8", "pg_catalog.float8":
		if notNull {
			return "float64"
		}
		if emitPointersForNull {
			return "*float64"
		}
		return "pgtype.Float8"

	case "real", "float4", "pg_catalog.float4":
		if notNull {
			return "float32"
		}
		if emitPointersForNull {
			return "*float32"
		}
		return "pgtype.Float4"

	case "numeric", "pg_catalog.numeric", "money":
		return "pgtype.Numeric"

	case "boolean", "bool", "pg_catalog.bool":
		if notNull {
			return "bool"
		}
		if emitPointersForNull {
			return "*bool"
		}
		return "pgtype.Bool"

	case "json", "pg_catalog.json":
		return "[]byte"

	case "jsonb", "pg_catalog.jsonb":
		return "[]byte"

	case "bytea", "blob", "pg_catalog.bytea":
		return "[]byte"

	case "date":
		return "pgtype.Date"

	case "pg_catalog.time", "time", "time without time zone":
		return "pgtype.Time"

	case "pg_catalog.timetz", "timetz", "time with time zone":
		if notNull {
			return "time.Time"
		}
		if emitPointersForNull {
			return "*time.Time"
		}
		return "sql.NullTime"

	case "pg_catalog.timestamp", "timestamp", "timestamp without time zone":
		return "pgtype.Timestamp"

	case "pg_catalog.timestamptz", "timestamptz", "timestamp with time zone":
		return "pgtype.Timestamptz"

	case "text", "pg_catalog.varchar", "varchar", "character varying", "pg_catalog.bpchar", "bpchar", "character", "string", "citext", "name":
		if notNull {
			return "string"
		}
		if emitPointersForNull {
			return "*string"
		}
		return "pgtype.Text"

	case "uuid":
		return "pgtype.UUID"

	case "inet":
		if notNull {
			return "netip.Addr"
		}
		return "*netip.Addr"

	case "cidr":
		if notNull {
			return "netip.Prefix"
		}
		return "*netip.Prefix"

	case "macaddr", "macaddr8":
		return "net.HardwareAddr"

	case "ltree", "lquery", "ltxtquery":
		// This module implements a data type ltree for representing labels
		// of data stored in a hierarchical tree-like structure. Extensive
		// facilities for searching through label trees are provided.
		//
		// https://www.postgresql.org/docs/current/ltree.html
		if notNull {
			return "string"
		}
		if emitPointersForNull {
			return "*string"
		}
		return "pgtype.Text"

	case "interval", "pg_catalog.interval":
		return "pgtype.Interval"

	case "daterange":
		return "pgtype.Range[pgtype.Date]"

	case "datemultirange":
		return "pgtype.Multirange[pgtype.Range[pgtype.Date]]"

	case "tsrange":
		return "pgtype.Range[pgtype.Timestamp]"

	case "tsmultirange":
		return "pgtype.Multirange[pgtype.Range[pgtype.Timestamp]]"

	case "tstzrange":
		return "pgtype.Range[pgtype.Timestamptz]"

	case "tstzmultirange":
		return "pgtype.Multirange[pgtype.Range[pgtype.Timestamptz]]"

	case "numrange":
		return "pgtype.Range[pgtype.Numeric]"

	case "nummultirange":
		return "pgtype.Multirange[pgtype.Range[pgtype.Numeric]]"

	case "int4range":
		return "pgtype.Range[pgtype.Int4]"

	case "int4multirange":
		return "pgtype.Multirange[pgtype.Range[pgtype.Int4]]"

	case "int8range":
		return "pgtype.Range[pgtype.Int8]"

	case "int8multirange":
		return "pgtype.Multirange[pgtype.Range[pgtype.Int8]]"

	case "hstore":
		return "pgtype.Hstore"

	case "bit", "varbit", "bit varying", "pg_catalog.bit", "pg_catalog.varbit":
		return "pgtype.Bits"

	case "cid":
		return "pgtype.Uint32"

	case "oid":
		return "pgtype.Uint32"

	case "tid":
		return "pgtype.TID"

	case "xid":
		return "pgtype.Uint32"

	case "xid8":
		return "pgtype.Uint64"

	case "box":
		return "pgtype.Box"

	case "circle":
		return "pgtype.Circle"

	case "line":
		return "pgtype.Line"

	case "lseg":
		return "pgtype.Lseg"

	case "path":
		return "pgtype.Path"

	case "point":
		return "pgtype.Point"

	case "polygon":
		return "pgtype.Polygon"

	case "vector":
		if emitPointersForNull {
			return "*pgvector.Vector"
		} else {
			return "pgvector.Vector"
		}

	case "void":
		// A void value can only be scanned into an empty interface.
		return "any"

	case "any":
		return "any"

	default:
		rel, err := parseIdentifierString(columnType)
		if err != nil {
			// TODO: Should this actually return an error here?
			return "any"
		}
		if rel.Schema == "" {
			rel.Schema = req.Catalog.DefaultSchema
		}

		for _, schema := range req.Catalog.Schemas {
			if schema.Name == "pg_catalog" || schema.Name == "information_schema" {
				continue
			}

			for _, enum := range schema.Enums {
				if rel.Name == enum.Name && rel.Schema == schema.Name {
					if notNull {
						if schema.Name == req.Catalog.DefaultSchema {
							return StructName(enum.Name, options)
						}
						return StructName(schema.Name+"_"+enum.Name, options)
					} else {
						nullPrefix := "Null"
						if emitPointersForNullEnums {
							nullPrefix = "*"
						}
						if schema.Name == req.Catalog.DefaultSchema {
							return nullPrefix + StructName(enum.Name, options)
						}
						return nullPrefix + StructName(schema.Name+"_"+enum.Name, options)
					}
				}
			}

			for _, ct := range schema.CompositeTypes {
				if rel.Name == ct.Name && rel.Schema == schema.Name {
					if notNull {
						return "string"
					}
					if emitPointersForNull {
						return "*string"
					}
					return "sql.NullString"
				}
			}
		}
	}

	if debug.Active {
		log.Printf("unknown PostgreSQL type: %s\n", columnType)
	}
	// TODO: some parameters are any, because PostgreSQL reports bit and enum
	// names with capital letters in quotes, and an enum on the search_path
	// without its schema.
	return "any"
}
