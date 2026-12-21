package ast

type ObjectType uint

func (n *ObjectType) Pos() int {
	return 0
}

// The object types the catalog reads, numbered as PostgreSQL's parser numbers
// them, which is what an engine's converter records.
const (
	ObjectTypeMatView ObjectType = 24
)
