package types

// Builtin is the signature for a built-in function.
// Every module exposes its operations as a map[string]Builtin.
type Builtin func(args []Value) (Value, error)
