package compiler

import (
	"context"
	"errors"
	"fmt"

	"github.com/nikolayk812/pgc/internal/analyzer"
	"github.com/nikolayk812/pgc/internal/config"
	"github.com/nikolayk812/pgc/internal/dbmanager"
	"github.com/nikolayk812/pgc/internal/engine/postgresql"
	pganalyze "github.com/nikolayk812/pgc/internal/engine/postgresql/analyzer"
	"github.com/nikolayk812/pgc/internal/opts"
	"github.com/nikolayk812/pgc/internal/sql/catalog"
)

type Compiler struct {
	conf     config.SQL
	combo    config.CombinedSettings
	catalog  *catalog.Catalog
	parser   Parser
	result   *Result
	analyzer analyzer.Analyzer
	client   dbmanager.Client
	selector selector

	schema []string
}

func NewCompiler(conf config.SQL, combo config.CombinedSettings, parserOpts opts.Parser) (*Compiler, error) {
	c := &Compiler{conf: conf, combo: combo}

	if conf.Database != nil && conf.Database.Managed {
		client := dbmanager.NewClient(combo.Global.Servers)
		c.client = client
	}

	switch conf.Engine {
	case config.EnginePostgreSQL:
		c.parser = postgresql.NewParser()
		c.catalog = postgresql.NewCatalog()
		c.selector = newDefaultSelector()

		if conf.Analyzer.Database == nil || *conf.Analyzer.Database {
			if conf.Database == nil {
				return nil, errors.New("no database configured: set database.uri to a PostgreSQL database with your schema applied, or set database.managed to true")
			}
			c.analyzer = analyzer.Cached(
				pganalyze.New(c.client, *conf.Database),
				combo.Global,
				*conf.Database,
			)
		}
	default:
		return nil, fmt.Errorf("unknown engine: %s", conf.Engine)
	}
	return c, nil
}

func (c *Compiler) Catalog() *catalog.Catalog {
	return c.catalog
}

func (c *Compiler) ParseCatalog(schema []string) error {
	return c.parseCatalog(schema)
}

func (c *Compiler) ParseQueries(queries []string, o opts.Parser) error {
	r, err := c.parseQueries(o)
	if err != nil {
		return err
	}
	c.result = r
	return nil
}

func (c *Compiler) Result() *Result {
	return c.result
}

func (c *Compiler) Close(ctx context.Context) {
	if c.analyzer != nil {
		c.analyzer.Close(ctx)
	}
	if c.client != nil {
		c.client.Close(ctx)
	}
}
