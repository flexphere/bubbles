package vim

import keyvind "github.com/flexphere/keyvind"

// These helpers build a keyvind keymap in the operand-mode-switch model the
// input components share. The grammatical role of a binding is expressed by
// which matcher mode it lives in, not by a tag:
//
//   - keymapNormal  — NORMAL: where a key sequence resolves standalone.
//   - keymapOperand — operator-pending: where an operator reads its operand
//     (motions, find motions, text objects).
//   - keymapVisual  — VISUAL: motions and text objects resolve standalone
//     (extend/select) and d/c/y act on the selection immediately.
//
// These are keyvind matcher mode strings, distinct from the component-facing
// Mode enum (mode.go).
const (
	keymapNormal  = "normal"
	keymapOperand = "o"
	keymapVisual  = "visual"
)

// BindMotion adds a motion: standalone in NORMAL and an operand in the
// operator-pending mode (vim's nmap + omap).
func BindMotion(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapNormal, Keys: keys, Name: name})
	km.Map(keyvind.Mapping{Mode: keymapOperand, Keys: keys, Name: name})
}

// BindFindMotion adds a find motion (f/F/t/T) that captures the next keystroke
// as Command.Arg, standalone and as an operand.
func BindFindMotion(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapNormal, Keys: keys, Name: name, AwaitsArg: true})
	km.Map(keyvind.Mapping{Mode: keymapOperand, Keys: keys, Name: name, AwaitsArg: true})
}

// BindTextObject adds an operand-only binding (vim's omap target, e.g. iw, i").
func BindTextObject(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapOperand, Keys: keys, Name: name})
}

// BindAction adds a NORMAL-mode command that is not an operand (x, p, u, …).
func BindAction(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapNormal, Keys: keys, Name: name})
}

// BindArgAction adds a NORMAL-mode action that captures the next keystroke as
// Command.Arg (r → replace char).
func BindArgAction(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapNormal, Keys: keys, Name: name, AwaitsArg: true})
}

// BindOperator adds an operator that switches into the operator-pending mode to
// read its operand (d → dw/diw/dd). Doubled single-key operators (dd, yy, >>)
// resolve linewise.
func BindOperator(km *keyvind.Keymapper, keys, name string) {
	km.Operator(keyvind.OperatorMapping{Mode: keymapNormal, Keys: keys, Name: name, OperandMode: keymapOperand})
}

// BindVisual adds a standalone VISUAL-mode binding (a motion, a text object, or
// an action acting on the selection).
func BindVisual(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapVisual, Keys: keys, Name: name})
}

// BindVisualArg adds a VISUAL-mode binding that captures the next keystroke as
// Command.Arg (r, ").
func BindVisualArg(km *keyvind.Keymapper, keys, name string) {
	km.Map(keyvind.Mapping{Mode: keymapVisual, Keys: keys, Name: name, AwaitsArg: true})
}

// InitialMatcherMode is the mode a freshly built matcher starts in (NORMAL).
const InitialMatcherMode = keymapNormal
