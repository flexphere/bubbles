package textarea

import "github.com/flexphere/bubbles/internal/vim"

// Command (handler) names for the multi-line text area. Each name is bound to
// keys by the Bind* helpers in keymap.go (its grammatical role is the keyvind
// matcher mode it lives in) and dispatched in apply — referencing these
// constants keeps the keymap and the dispatch in sync and documents what each
// does. Operator, case and find-char names are shared with the editing core
// (vim.Cmd*, vim.Find*) and reused from there.
const (
	// motions
	cmdLeft          = "left"            // h
	cmdRight         = "right"           // l
	cmdUp            = "up"              // k
	cmdDown          = "down"            // j
	cmdBol           = "bol"             // 0: first column
	cmdEol           = "eol"             // $: end of line
	cmdFirstNonBlank = "first-non-blank" // ^
	cmdWordFwd       = "word-fwd"        // w
	cmdWordBack      = "word-back"       // b
	cmdWordEnd       = "word-end"        // e
	cmdGotoTop       = "goto-top"        // gg
	cmdGotoBottom    = "goto-bottom"     // G
	cmdRepeatFind    = "repeat-find"     // ;: repeat last f/t/F/T
	cmdRepeatFindRev = "repeat-find-rev" // ,: repeat it reversed

	// search
	cmdSearchFwd      = "search-fwd"       // /: regex search forward (opens a prompt)
	cmdSearchBack     = "search-back"      // ?: regex search backward
	cmdSearchNext     = "search-next"      // n: next match
	cmdSearchPrev     = "search-prev"      // N: previous match
	cmdSearchWordFwd  = "search-word-fwd"  // *: search the word under the cursor, forward
	cmdSearchWordBack = "search-word-back" // #: search it backward
	cmdMatchBracket   = "match-bracket"    // %: jump to the matching bracket

	// viewport
	cmdCenter       = "center"        // zz
	cmdScrollTop    = "scroll-top"    // zt
	cmdScrollBottom = "scroll-bottom" // zb
	cmdScreenTop    = "screen-top"    // H
	cmdScreenMid    = "screen-mid"    // M
	cmdScreenBottom = "screen-bottom" // L
	cmdHalfpageDown = "halfpage-down" // ctrl+d
	cmdHalfpageUp   = "halfpage-up"   // ctrl+u

	// marks / selection memory
	cmdSetMark       = "set-mark"        // m{x}: set mark x (arg: x)
	cmdGotoMarkExact = "goto-mark-exact" // `{x}: jump to mark x (arg: x)
	cmdGotoMarkLine  = "goto-mark-line"  // '{x}: jump to mark x's line (arg: x)
	cmdRestoreVisual = "restore-visual"  // gv: restore the last selection

	cmdSelectRegister = "select-register" // ": choose the register (arg: its name)
	cmdReplaceChar    = "replace-char"    // r: replace char(s)/selection (arg: the char)

	// line edits
	cmdJoin        = "join"         // J: join lines (with a space)
	cmdJoinNospace = "join-nospace" // gJ: join lines (no space)
	cmdVisJoin     = "vis-join"     // visual J
	cmdToggleChar  = "toggle-char"  // ~: toggle case of count chars
	cmdVisIndent   = "vis-indent"   // visual >
	cmdVisDedent   = "vis-dedent"   // visual <
	cmdVisLower    = "vis-lower"    // visual u: lower-case the selection
	cmdVisUpper    = "vis-upper"    // visual U: upper-case the selection
	cmdVisToggle   = "vis-toggle"   // visual ~: toggle case of the selection
	cmdDelChar     = "del-char"     // x
	cmdDelEol      = "del-eol"      // D: delete to end of line
	cmdChangeEol   = "change-eol"   // C: delete to EOL and enter INSERT
	cmdPasteAfter  = "paste-after"  // p
	cmdPasteBefore = "paste-before" // P

	// insert entry / new lines
	cmdInsertHere  = "insert-here"  // i
	cmdInsertAfter = "insert-after" // a
	cmdInsertEol   = "insert-eol"   // A
	cmdInsertBol   = "insert-bol"   // I
	cmdOpenBelow   = "open-below"   // o: open a line below and INSERT
	cmdOpenAbove   = "open-above"   // O: open a line above and INSERT

	// mode switches / visual
	cmdVisual       = "visual"         // v
	cmdVisualLine   = "visual-line"    // V
	cmdSwapEnds     = "swap-ends"      // visual o: swap selection ends
	cmdToVisualChar = "to-visual-char" // visual v: switch to charwise VISUAL
	cmdToVisualLine = "to-visual-line" // visual V: switch to VISUAL LINE
	cmdVisDelete    = "vis-delete"     // visual d/x
	cmdVisChange    = "vis-change"     // visual c
	cmdVisYank      = "vis-yank"       // visual y

	// misc
	cmdDotRepeat = "dot-repeat" // .
	cmdUndo      = "undo"       // u
	cmdRedo      = "redo"       // ctrl+r

	// operators (charwise/linewise; delete/change/yank/case are vim.Cmd*)
	cmdIndent = "indent" // >: shift right
	cmdDedent = "dedent" // <: shift left
)

// commandNames is every handler name this component knows — the local commands
// above plus the core-shared operator, case, find and text-object names. The
// keymap and apply must cover exactly this set (see TestCommandsAreInSync).
func commandNames() map[string]bool {
	names := []string{
		cmdLeft, cmdRight, cmdUp, cmdDown, cmdBol, cmdEol, cmdFirstNonBlank,
		cmdWordFwd, cmdWordBack, cmdWordEnd, cmdGotoTop, cmdGotoBottom,
		cmdRepeatFind, cmdRepeatFindRev,
		cmdSearchFwd, cmdSearchBack, cmdSearchNext, cmdSearchPrev,
		cmdSearchWordFwd, cmdSearchWordBack, cmdMatchBracket,
		cmdCenter, cmdScrollTop, cmdScrollBottom, cmdScreenTop, cmdScreenMid, cmdScreenBottom,
		cmdHalfpageDown, cmdHalfpageUp,
		cmdSetMark, cmdGotoMarkExact, cmdGotoMarkLine, cmdRestoreVisual,
		cmdSelectRegister, cmdReplaceChar,
		cmdJoin, cmdJoinNospace, cmdVisJoin, cmdToggleChar,
		cmdVisIndent, cmdVisDedent, cmdVisLower, cmdVisUpper, cmdVisToggle,
		cmdDelChar, cmdDelEol, cmdChangeEol, cmdPasteAfter, cmdPasteBefore,
		cmdInsertHere, cmdInsertAfter, cmdInsertEol, cmdInsertBol, cmdOpenBelow, cmdOpenAbove,
		cmdVisual, cmdVisualLine, cmdSwapEnds, cmdToVisualChar, cmdToVisualLine,
		cmdVisDelete, cmdVisChange, cmdVisYank,
		cmdDotRepeat, cmdUndo, cmdRedo,
		cmdIndent, cmdDedent,
		// core-shared
		vim.CmdDelete, vim.CmdChange, vim.CmdYank, vim.CmdUpper, vim.CmdLower, vim.CmdToggle,
		vim.FindFwd, vim.FindBack, vim.TillFwd, vim.TillBack,
	}
	set := make(map[string]bool, len(names)+len(vim.TextObjects))
	for _, n := range names {
		set[n] = true
	}
	for _, t := range vim.TextObjects {
		set[t.Name] = true
	}
	return set
}
