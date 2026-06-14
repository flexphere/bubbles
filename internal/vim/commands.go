package vim

// Operator command names matched by the editing core. A component's keymap binds
// keys (d, c, y, gU, gu, g~) to these handler names; OperatorOf and CaseFor
// resolve them here, so the component and the core must agree on the spelling —
// referencing these constants from both sides keeps them in sync.
const (
	// CmdDelete deletes the operated range (operator d).
	CmdDelete = "delete"
	// CmdChange deletes the range and enters INSERT (operator c).
	CmdChange = "change"
	// CmdYank copies the range without changing the buffer (operator y).
	CmdYank = "yank"
	// CmdUpper upper-cases the range (operator gU).
	CmdUpper = "upper"
	// CmdLower lower-cases the range (operator gu).
	CmdLower = "lower"
	// CmdToggle toggles the case of each rune in the range (operator g~).
	CmdToggle = "toggle"
)
