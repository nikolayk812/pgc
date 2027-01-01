package preprocess

import (
	"github.com/nikolayk812/pgc/internal/config"
)

// Dialect describes the lexical rules the preprocessor needs to walk a query
// without parsing it: how the dialect quotes strings and identifiers, how it
// writes comments and which placeholder syntax it accepts.
//
// The preprocessor never interprets SQL. It only needs to know enough to skip
// the regions of a query where sqlc syntax must not be rewritten.
type Dialect struct {
	// AtSign reports whether a bare "@name" is sqlc named-parameter syntax.
	AtSign bool

	// DollarQuote reports whether $tag$ ... $tag$ string literals are valid.
	DollarQuote bool

	// DollarNumber reports whether $1 is a bind parameter.
	DollarNumber bool

	// NestedBlockComment reports whether /* ... /* ... */ ... */ nests.
	NestedBlockComment bool

	// FoldIdentifier reports whether the dialect lowercases unquoted
	// identifiers. It decides the case of a parameter named by a bare
	// reference, e.g. sqlc.arg(FooBar).
	FoldIdentifier bool
}

var dialects = map[config.Engine]Dialect{
	config.EnginePostgreSQL: {
		AtSign:             true,
		DollarQuote:        true,
		DollarNumber:       true,
		NestedBlockComment: true,
		FoldIdentifier:     true,
	},
}

// DialectFor returns the lexical rules for an engine, and whether the engine is
// preprocessed at all.
func DialectFor(engine config.Engine) (Dialect, bool) {
	d, ok := dialects[engine]
	return d, ok
}
