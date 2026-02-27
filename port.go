package types

// PortRequest is a message from the core to a module actor.
// The core encounters a port function during evaluation, sends
// the arguments to the owning module, and blocks for the reply.
type PortRequest struct {
	Name  string  // function name
	Args  []Value // arguments
	Reply chan<- PortResult
}

// PortResult is a module actor's response to a port call.
type PortResult struct {
	Value Value
	Err   error
}

// EvalRequest is a message from a module actor to the core.
// A module (e.g. HTTP, MCP) receives an external event and asks
// the core to evaluate an expression.
type EvalRequest struct {
	Expr  string // s-expression to evaluate
	Reply chan<- EvalResult
}

// EvalResult is the core's response to an eval request.
type EvalResult struct {
	Value Value
	Err   error
}
