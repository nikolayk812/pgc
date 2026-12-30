# AST Utilities Package - Claude Code Guide

This package provides utilities for traversing AST nodes.

## Key Functions

### Walk
`Walk(f Visitor, node ast.Node)` traverses the AST depth-first, calling `f.Visit()` on each node.

```go
type Visitor interface {
    Visit(node ast.Node) Visitor
}
```

**Important**: When adding new AST node types, you MUST add a case to the switch statement in `walk.go`, otherwise you'll get a panic:
```
panic: walk: unexpected node type *ast.YourNewType
```

### Search
`Search(root ast.Node, fn func(ast.Node) bool) *ast.List` finds all nodes matching a predicate.

### Join
`Join(list *ast.List, sep string) string` joins string nodes with a separator.

## Adding Support for New AST Nodes

When you create a new AST node type, you must update `walk.go`:

### In walk.go
Add a case that walks all child nodes:
```go
case *ast.YourNewType:
    if n.ChildField != nil {
        Walk(f, n.ChildField)
    }
    if n.ChildList != nil {
        Walk(f, n.ChildList)
    }
```

For leaf nodes with no children:
```go
case *ast.YourNewType:
    // Leaf node - no children to traverse
```

## Common Patterns

### Finding All Tables in a Statement
```go
var tv tableVisitor
astutils.Walk(&tv, stmt.FromClause)
// tv.list now contains all RangeVar nodes
```

Note that sqlc syntax (`sqlc.arg()`, `@name`) is *not* handled here. It is
rewritten to native SQL by `internal/sql/preprocess` before the engine parses a
query, so a node type missing from walk.go can no longer silently
drop a parameter.

## Node Types That Must Be Handled

All node types in `internal/sql/ast/` must have cases in walk.go. Key MySQL-specific nodes:
- `IntervalExpr` - INTERVAL expressions
- `OnDuplicateKeyUpdate` - MySQL ON DUPLICATE KEY UPDATE
- `ParenExpr` - Parenthesized expressions
- `VariableExpr` - MySQL user variables (@var)

## Debugging Tips

If you see a panic like:
```
panic: walk: unexpected node type *ast.SomeType
```

Check that `SomeType` has a case in `walk.go`.
