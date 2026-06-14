package textinput

import (
	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// buildMatcher builds the single-line input's vim keymap across three keyvind
// matcher modes — NORMAL, the operator-pending mode, and VISUAL — and returns a
// matcher over it. It is the textarea keymap minus the multi-line commands (no
// up/down, gg/G, search, marks, scrolling, indent, or VISUAL LINE). A binding's
// role is its placement (see internal/vim/keymapper.go).
func buildMatcher() *keyvind.Matcher {
	return keyvind.NewMatcher(buildKeymaps(), vim.InitialMatcherMode)
}

func buildKeymaps() map[string]*keyvind.Keymap {
	km := keyvind.NewKeymapper()

	motion := func(keys, name string) { vim.BindMotion(km, keys, name); vim.BindVisual(km, keys, name) }
	find := func(keys, name string) { vim.BindFindMotion(km, keys, name); vim.BindVisualArg(km, keys, name) }
	textObject := func(keys, name string) { vim.BindTextObject(km, keys, name); vim.BindVisual(km, keys, name) }
	sharedArg := func(keys, name string) { vim.BindArgAction(km, keys, name); vim.BindVisualArg(km, keys, name) }

	// Motions (single line: no vertical motions or goto-top/bottom).
	motion("h", cmdLeft)
	motion("l", cmdRight)
	motion("0", cmdBol)
	motion("$", cmdEol)
	motion("^", cmdFirstNonBlank)
	motion("w", cmdWordFwd)
	motion("b", cmdWordBack)
	motion("e", cmdWordEnd)
	motion(";", cmdRepeatFind)
	motion(",", cmdRepeatFindRev)
	find("f", vim.FindFwd)
	find("F", vim.FindBack)
	find("t", vim.TillFwd)
	find("T", vim.TillBack)
	sharedArg("r", cmdReplaceChar)
	sharedArg(`"`, cmdSelectRegister)

	// Text objects (operand + visual standalone).
	for _, t := range vim.TextObjects {
		textObject(t.Keys, t.Name)
	}

	// Operators (NORMAL → operand mode).
	vim.BindOperator(km, "d", vim.CmdDelete)
	vim.BindOperator(km, "c", vim.CmdChange)
	vim.BindOperator(km, "y", vim.CmdYank)
	vim.BindOperator(km, "gU", vim.CmdUpper)
	vim.BindOperator(km, "gu", vim.CmdLower)
	vim.BindOperator(km, "g~", vim.CmdToggle)

	// Normal-only actions.
	vim.BindAction(km, "x", cmdDelChar)
	vim.BindAction(km, "D", cmdDelEol)
	vim.BindAction(km, "C", cmdChangeEol)
	vim.BindAction(km, "~", cmdToggleChar)
	vim.BindAction(km, "p", cmdPasteAfter)
	vim.BindAction(km, "P", cmdPasteBefore)
	vim.BindAction(km, "i", cmdInsertHere)
	vim.BindAction(km, "a", cmdInsertAfter)
	vim.BindAction(km, "A", cmdInsertEol)
	vim.BindAction(km, "I", cmdInsertBol)
	vim.BindAction(km, "v", cmdVisual)
	vim.BindAction(km, "u", cmdUndo)
	vim.BindAction(km, "<C-r>", cmdRedo)
	vim.BindAction(km, ".", cmdDotRepeat)

	// Visual-only actions.
	vim.BindVisual(km, "o", cmdSwapEnds)
	vim.BindVisual(km, "d", cmdVisDelete)
	vim.BindVisual(km, "x", cmdVisDelete)
	vim.BindVisual(km, "c", cmdVisChange)
	vim.BindVisual(km, "y", cmdVisYank)
	vim.BindVisual(km, "u", cmdVisLower)
	vim.BindVisual(km, "U", cmdVisUpper)
	vim.BindVisual(km, "~", cmdVisToggle)

	keymaps, _, err := km.Build(keyvind.Key{})
	if err != nil {
		panic("textinput: " + err.Error())
	}
	return keymaps
}
