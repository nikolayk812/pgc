package compiler

import (
	"sort"

	analyzer "github.com/nikolayk812/pgc/internal/analysis"
	"github.com/nikolayk812/pgc/internal/source"
	"github.com/nikolayk812/pgc/internal/sql/ast"
	"github.com/nikolayk812/pgc/internal/sql/preprocess"
)

type analysis struct {
	Columns    []*Column
	Parameters []Parameter
	Query      string
}

func convertTableName(id *analyzer.Identifier) *ast.TableName {
	if id == nil {
		return nil
	}
	return &ast.TableName{
		Catalog: id.Catalog,
		Schema:  id.Schema,
		Name:    id.Name,
	}
}

func convertTypeName(id *analyzer.Identifier) *ast.TypeName {
	if id == nil {
		return nil
	}
	return &ast.TypeName{
		Catalog: id.Catalog,
		Schema:  id.Schema,
		Name:    id.Name,
	}
}

func convertColumn(c *analyzer.Column) *Column {
	length := int(c.Length)
	return &Column{
		Name:         c.Name,
		OriginalName: c.OriginalName,
		DataType:     c.DataType,
		NotNull:      c.NotNull,
		Unsigned:     c.Unsigned,
		IsArray:      c.IsArray,
		ArrayDims:    int(c.ArrayDims),
		Comment:      c.Comment,
		Length:       &length,
		IsNamedParam: c.IsNamedParam,
		IsFuncCall:   c.IsFuncCall,
		Scope:        c.Scope,
		Table:        convertTableName(c.Table),
		TableAlias:   c.TableAlias,
		Type:         convertTypeName(c.Type),
		EmbedTable:   convertTableName(c.EmbedTable),
	}
}

func combineAnalysis(prev *analysis, a *analyzer.Analysis) *analysis {
	var cols []*Column
	for _, c := range a.Columns {
		cols = append(cols, convertColumn(c))
	}
	var params []Parameter
	for _, p := range a.Params {
		params = append(params, Parameter{
			Number: int(p.Number),
			Column: convertColumn(p.Column),
		})
	}
	if len(prev.Columns) == len(cols) {
		for i := range prev.Columns {
			// Only override column types if the analyzer provides a specific type
			// (not "any"), since the catalog-based inference may have better info
			if cols[i].DataType != "any" {
				prev.Columns[i].DataType = cols[i].DataType
				prev.Columns[i].IsArray = cols[i].IsArray
				prev.Columns[i].ArrayDims = cols[i].ArrayDims
			}
		}
	} else {
		embedding := false
		for i := range prev.Columns {
			if prev.Columns[i].EmbedTable != nil {
				embedding = true
			}
		}
		if !embedding {
			prev.Columns = cols
		}
	}
	if len(prev.Parameters) == len(params) {
		for i := range prev.Parameters {
			prev.Parameters[i].Column.DataType = params[i].Column.DataType
			prev.Parameters[i].Column.IsArray = params[i].Column.IsArray
			// TODO: PostgreSQL does not report array dimensions, so an int[][]
			// parameter becomes []int32.
			prev.Parameters[i].Column.ArrayDims = params[i].Column.ArrayDims
		}
	} else {
		prev.Parameters = params
	}
	return prev
}

// inferQuery works out what PostgreSQL does not report: names, nullability and
// the query with its stars expanded. PostgreSQL has already accepted the query,
// but buildQueryCatalog and outputColumns can still fail for it. Their errors are
// ignored: they only mean that pgc cannot work something out.
func (c *Compiler) inferQuery(raw *ast.RawStmt, query string, pre *preprocess.Statement) (*analysis, error) {
	refs := uniqueParamRefs(findParameters(raw.Stmt))
	sort.Slice(refs, func(i, j int) bool { return refs[i].ref.Number < refs[j].ref.Number })

	qc, _ := c.buildQueryCatalog(c.catalog, raw.Stmt, pre.Embeds)
	params := c.resolveCatalogRefs(qc, rangeVars(raw.Stmt), refs, pre.Params, pre.Embeds)
	cols, _ := c.outputColumns(qc, raw.Stmt)

	edits, err := c.expand(qc, raw)
	if err != nil {
		return nil, err
	}
	expanded, err := source.Mutate(query, edits)
	if err != nil {
		return nil, err
	}

	return &analysis{
		Columns:    cols,
		Parameters: params,
		Query:      expanded,
	}, nil
}
