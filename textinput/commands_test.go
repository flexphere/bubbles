package textinput

import (
	"testing"

	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// boundNames is every command name bound across the matcher's keymaps (see
// buildKeymaps), collected by walking each mode's bindings.
func boundNames() map[string]bool {
	bound := make(map[string]bool)
	for _, km := range buildKeymaps() {
		for _, b := range km.Bindings() {
			bound[b.Name] = true
		}
	}
	return bound
}

// TestCommandsAreInSync: every bound key names a documented command, and every
// documented command is bound to at least one key. Catches typos in a binding
// and commands left dangling (documented but unbound, or vice versa).
func TestCommandsAreInSync(t *testing.T) {
	known := commandNames()
	bound := boundNames()
	for name := range bound {
		if !known[name] {
			t.Errorf("command %q is bound but is not a documented command constant", name)
		}
	}
	for name := range known {
		if !bound[name] {
			t.Errorf("command %q is documented but never bound to a key", name)
		}
	}
}

// TestCommandsAreHandled: every command reaches a handler — either a special
// branch in apply (operator / text object / find / repeat / dot) or a
// dispatchAction case. Catches a bound command with no dispatch case.
func TestCommandsAreHandled(t *testing.T) {
	for name := range commandNames() {
		if isSpecialDispatch(name) {
			continue
		}
		m := New()
		if !m.dispatchAction(keyvind.Command{Target: &keyvind.Binding{Name: name}}) {
			t.Errorf("command %q has no dispatchAction case (and is not special-dispatched)", name)
		}
	}
}

// isSpecialDispatch reports names that apply handles before dispatchAction.
func isSpecialDispatch(name string) bool {
	if vim.IsFindKind(name) || vim.IsTextObject(name) {
		return true
	}
	switch name {
	case vim.CmdDelete, vim.CmdChange, vim.CmdYank, vim.CmdUpper, vim.CmdLower, vim.CmdToggle:
		return true // operators (c.Operator branch)
	case cmdRepeatFind, cmdRepeatFindRev, cmdDotRepeat:
		return true
	}
	return false
}
