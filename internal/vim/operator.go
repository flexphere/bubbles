package vim

import "unicode"

// Operator is the kind of edit an operator (d/c/y) performs.
type Operator int

const (
	// OpDelete deletes the operated range.
	OpDelete Operator = iota
	// OpChange deletes the range and enters INSERT.
	OpChange
	// OpYank copies the range without changing the buffer.
	OpYank
)

// OperatorOf maps a keyvind operator handler name to its Operator kind.
func OperatorOf(name string) Operator {
	switch name {
	case CmdChange:
		return OpChange
	case CmdYank:
		return OpYank
	default:
		return OpDelete
	}
}

// CaseFor maps a case-conversion operator name (upper / lower / toggle) to the
// rune transform it applies. ok is false for any other name, so callers can use
// it as the "is this a case operator?" test.
func CaseFor(name string) (fn func(rune) rune, ok bool) {
	switch name {
	case CmdUpper:
		return unicode.ToUpper, true
	case CmdLower:
		return unicode.ToLower, true
	case CmdToggle:
		return ToggleCase, true
	}
	return nil, false
}
