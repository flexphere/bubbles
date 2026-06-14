package textarea

import (
	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// buildMatcher builds the textarea's vim keymap across three keyvind matcher
// modes — NORMAL, the operator-pending mode, and VISUAL — and returns a matcher
// over it. A binding's role is its placement (see internal/vim/keymapper.go): a
// motion lives in NORMAL + operand + VISUAL, a text object in operand (to
// complete an operator) + VISUAL (standalone select), an operator in NORMAL
// pointing at the operand mode, and a visual action only in VISUAL.
func buildMatcher() *keyvind.Matcher {
	return keyvind.NewMatcher(buildKeymaps(), vim.InitialMatcherMode)
}

func buildKeymaps() map[string]*keyvind.Keymap {
	km := keyvind.NewKeymapper()

	// motion: standalone in NORMAL and VISUAL, an operand in the operator mode.
	motion := func(keys, name string) { vim.BindMotion(km, keys, name); vim.BindVisual(km, keys, name) }
	// find: like motion but captures the target char (f/F/t/T).
	find := func(keys, name string) { vim.BindFindMotion(km, keys, name); vim.BindVisualArg(km, keys, name) }
	// textObject: completes an operator (operand mode) and selects in VISUAL.
	textObject := func(keys, name string) { vim.BindTextObject(km, keys, name); vim.BindVisual(km, keys, name) }
	// sharedArg: an arg-capturing command identical in NORMAL and VISUAL.
	sharedArg := func(keys, name string) { vim.BindArgAction(km, keys, name); vim.BindVisualArg(km, keys, name) }

	// Motions.
	motion("h", cmdLeft)
	motion("l", cmdRight)
	motion("j", cmdDown)
	motion("k", cmdUp)
	motion("0", cmdBol)
	motion("$", cmdEol)
	motion("^", cmdFirstNonBlank)
	motion("w", cmdWordFwd)
	motion("b", cmdWordBack)
	motion("e", cmdWordEnd)
	motion("gg", cmdGotoTop)
	motion("G", cmdGotoBottom)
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
	vim.BindOperator(km, ">", cmdIndent)
	vim.BindOperator(km, "<lt>", cmdDedent)
	vim.BindOperator(km, "gU", vim.CmdUpper)
	vim.BindOperator(km, "gu", vim.CmdLower)
	vim.BindOperator(km, "g~", vim.CmdToggle)

	// Normal-only actions.
	vim.BindAction(km, "x", cmdDelChar)
	vim.BindAction(km, "~", cmdToggleChar)
	vim.BindAction(km, "J", cmdJoin)
	vim.BindAction(km, "gJ", cmdJoinNospace)
	vim.BindAction(km, "D", cmdDelEol)
	vim.BindAction(km, "C", cmdChangeEol)
	vim.BindAction(km, "p", cmdPasteAfter)
	vim.BindAction(km, "P", cmdPasteBefore)
	vim.BindAction(km, "u", cmdUndo)
	vim.BindAction(km, "<C-r>", cmdRedo)
	vim.BindAction(km, ".", cmdDotRepeat)
	vim.BindAction(km, "/", cmdSearchFwd)
	vim.BindAction(km, "?", cmdSearchBack)
	vim.BindAction(km, "n", cmdSearchNext)
	vim.BindAction(km, "N", cmdSearchPrev)
	vim.BindAction(km, "*", cmdSearchWordFwd)
	vim.BindAction(km, "#", cmdSearchWordBack)
	vim.BindAction(km, "%", cmdMatchBracket)
	vim.BindAction(km, "zz", cmdCenter)
	vim.BindAction(km, "zt", cmdScrollTop)
	vim.BindAction(km, "zb", cmdScrollBottom)
	vim.BindAction(km, "H", cmdScreenTop)
	vim.BindAction(km, "M", cmdScreenMid)
	vim.BindAction(km, "L", cmdScreenBottom)
	vim.BindAction(km, "<C-d>", cmdHalfpageDown)
	vim.BindAction(km, "<C-u>", cmdHalfpageUp)
	vim.BindArgAction(km, "m", cmdSetMark)
	vim.BindArgAction(km, "`", cmdGotoMarkExact)
	vim.BindArgAction(km, "'", cmdGotoMarkLine)
	vim.BindAction(km, "gv", cmdRestoreVisual)
	vim.BindAction(km, "i", cmdInsertHere)
	vim.BindAction(km, "a", cmdInsertAfter)
	vim.BindAction(km, "A", cmdInsertEol)
	vim.BindAction(km, "I", cmdInsertBol)
	vim.BindAction(km, "o", cmdOpenBelow)
	vim.BindAction(km, "O", cmdOpenAbove)
	vim.BindAction(km, "v", cmdVisual)
	vim.BindAction(km, "V", cmdVisualLine)

	// Visual-only actions.
	vim.BindVisual(km, "u", cmdVisLower)
	vim.BindVisual(km, "U", cmdVisUpper)
	vim.BindVisual(km, "~", cmdVisToggle)
	vim.BindVisual(km, "J", cmdVisJoin)
	vim.BindVisual(km, ">", cmdVisIndent)
	vim.BindVisual(km, "<lt>", cmdVisDedent)
	vim.BindVisual(km, "o", cmdSwapEnds)
	vim.BindVisual(km, "d", cmdVisDelete)
	vim.BindVisual(km, "x", cmdVisDelete)
	vim.BindVisual(km, "c", cmdVisChange)
	vim.BindVisual(km, "y", cmdVisYank)
	vim.BindVisual(km, "v", cmdToVisualChar)
	vim.BindVisual(km, "V", cmdToVisualLine)

	keymaps, _, err := km.Build(keyvind.Key{})
	if err != nil {
		panic("textarea: " + err.Error())
	}
	return keymaps
}
