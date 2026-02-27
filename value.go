package types

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ValueKind identifies the runtime type of a Value.
type ValueKind int

const (
	ValInt    ValueKind = iota
	ValFloat
	ValBool
	ValString
	ValFn
	ValList
	ValMap
	ValNil
)

// FnValue holds the data for a function value.
type FnValue struct {
	Params []string // parameter names
	Body   *Node    // body expression (with NodeRefs)
	NodeID string   // originating graph node ID
}

// Value is the universal runtime value. Tagged union.
type Value struct {
	Kind  ValueKind
	Int   int64
	Float float64
	Bool  bool
	Str   string
	Fn    *FnValue          // only for ValFn
	List  *[]Value          // pointer keeps Value comparable
	Map   *map[string]Value // pointer keeps Value comparable
}

// Constructors

func IntVal(n int64) Value     { return Value{Kind: ValInt, Int: n} }
func FloatVal(f float64) Value { return Value{Kind: ValFloat, Float: f} }
func BoolVal(b bool) Value     { return Value{Kind: ValBool, Bool: b} }
func StringVal(s string) Value { return Value{Kind: ValString, Str: s} }
func FnVal(fn *FnValue) Value  { return Value{Kind: ValFn, Fn: fn} }
func NilVal() Value            { return Value{Kind: ValNil} }

func ListVal(elems []Value) Value {
	return Value{Kind: ValList, List: &elems}
}

func MapVal(m map[string]Value) Value {
	return Value{Kind: ValMap, Map: &m}
}

// Truthy implements nil-as-flow: nil and false are falsy, everything else is truthy.
func (v Value) Truthy() bool {
	switch v.Kind {
	case ValNil:
		return false
	case ValBool:
		return v.Bool
	default:
		return true
	}
}

// String returns the display representation of a Value.
func (v Value) String() string {
	switch v.Kind {
	case ValInt:
		return strconv.FormatInt(v.Int, 10)
	case ValFloat:
		return strconv.FormatFloat(v.Float, 'g', -1, 64)
	case ValBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case ValString:
		return v.Str
	case ValFn:
		return fmt.Sprintf("<fn(%s)>", strings.Join(v.Fn.Params, ", "))
	case ValList:
		elems := *v.List
		parts := make([]string, len(elems))
		for i, e := range elems {
			if e.Kind == ValString {
				parts[i] = fmt.Sprintf("%q", e.Str)
			} else {
				parts[i] = e.String()
			}
		}
		return "(list " + strings.Join(parts, " ") + ")"
	case ValMap:
		m := *v.Map
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys)*2)
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%q", k))
			val := m[k]
			if val.Kind == ValString {
				parts = append(parts, fmt.Sprintf("%q", val.Str))
			} else {
				parts = append(parts, val.String())
			}
		}
		return "(dict " + strings.Join(parts, " ") + ")"
	case ValNil:
		return "nil"
	default:
		return fmt.Sprintf("<unknown:%d>", v.Kind)
	}
}

// KindName returns the human-readable name of the value's type.
func (v Value) KindName() string {
	switch v.Kind {
	case ValInt:
		return "Int"
	case ValFloat:
		return "Float"
	case ValBool:
		return "Bool"
	case ValString:
		return "String"
	case ValFn:
		return "Fn"
	case ValList:
		return "List"
	case ValMap:
		return "Map"
	case ValNil:
		return "Nil"
	default:
		return "Unknown"
	}
}
