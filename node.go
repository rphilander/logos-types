package types

import (
	"fmt"
	"strconv"
	"strings"
)

// NodeKind identifies the type of an AST node.
type NodeKind int

const (
	NodeInt    NodeKind = iota
	NodeFloat
	NodeBool
	NodeString
	NodeSymbol
	NodeList
	NodeRef // resolved reference: Str = original symbol name, Ref = node ID
	NodeNil
)

// Node is an s-expression AST node. Immutable once created.
type Node struct {
	Kind     NodeKind
	Int      int64
	Float    float64
	Bool     bool
	Str      string  // symbol name (NodeSymbol), string value (NodeString), original symbol name (NodeRef)
	Ref      string  // node ID, used only for NodeRef
	Children []*Node // used only for NodeList
}

func (n *Node) String() string {
	switch n.Kind {
	case NodeInt:
		return strconv.FormatInt(n.Int, 10)
	case NodeFloat:
		return strconv.FormatFloat(n.Float, 'g', -1, 64)
	case NodeBool:
		if n.Bool {
			return "true"
		}
		return "false"
	case NodeString:
		return fmt.Sprintf("%q", n.Str)
	case NodeSymbol:
		return n.Str
	case NodeRef:
		return n.Str
	case NodeNil:
		return "nil"
	case NodeList:
		parts := make([]string, len(n.Children))
		for i, c := range n.Children {
			parts[i] = c.String()
		}
		return "(" + strings.Join(parts, " ") + ")"
	default:
		return "<unknown>"
	}
}
