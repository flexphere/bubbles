package textinput

import "github.com/flexphere/bubbles/internal/vim"

// Command (handler) names for the single-line input. Each name is bound to keys
// by the Bind* helpers in keymap.go (its grammatical role is the keyvind matcher
// mode it lives in) and dispatched in apply — referencing these constants keeps
// the keymap and the dispatch in sync and documents what each does. Operator,
// case and find-char names are shared with the editing core (vim.Cmd*,
// vim.Find*), so they are reused from there.
const (
	cmdLeft          = "left"            // h: one column left
	cmdRight         = "right"           // l: one column right
	cmdBol           = "bol"             // 0: first column
	cmdEol           = "eol"             // $: just past the last char
	cmdFirstNonBlank = "first-non-blank" // ^: first non-blank column
	cmdWordFwd       = "word-fwd"        // w: start of the next word
	cmdWordBack      = "word-back"       // b: start of the previous word
	cmdWordEnd       = "word-end"        // e: end of the next word
	cmdRepeatFind    = "repeat-find"     // ;: repeat the last f/t/F/T
	cmdRepeatFindRev = "repeat-find-rev" // ,: repeat it reversed

	cmdDelChar        = "del-char"        // x: delete count chars at the cursor
	cmdDelEol         = "del-eol"         // D: delete to end of line
	cmdChangeEol      = "change-eol"      // C: delete to EOL and enter INSERT
	cmdToggleChar     = "toggle-char"     // ~: toggle case of count chars
	cmdPasteAfter     = "paste-after"     // p: paste after the cursor
	cmdPasteBefore    = "paste-before"    // P: paste before the cursor
	cmdReplaceChar    = "replace-char"    // r: replace char(s)/selection (arg: the char)
	cmdSelectRegister = "select-register" // ": choose the register (arg: its name)

	cmdInsertHere  = "insert-here"  // i: INSERT at the cursor
	cmdInsertAfter = "insert-after" // a: INSERT after the cursor
	cmdInsertEol   = "insert-eol"   // A: INSERT at end of line
	cmdInsertBol   = "insert-bol"   // I: INSERT at first non-blank

	cmdVisual    = "visual"     // v: enter VISUAL
	cmdUndo      = "undo"       // u
	cmdRedo      = "redo"       // ctrl+r
	cmdDotRepeat = "dot-repeat" // .: repeat the last change

	cmdSwapEnds  = "swap-ends"  // o: swap selection anchor and cursor
	cmdVisDelete = "vis-delete" // d/x: delete the selection
	cmdVisChange = "vis-change" // c: change the selection
	cmdVisYank   = "vis-yank"   // y: yank the selection
	cmdVisLower  = "vis-lower"  // u: lower-case the selection
	cmdVisUpper  = "vis-upper"  // U: upper-case the selection
	cmdVisToggle = "vis-toggle" // ~: toggle case of the selection
)

// commandNames is every handler name this component knows — the local commands
// above plus the core-shared operator, case, find and text-object names. The
// keymap and apply must cover exactly this set (see TestCommandsAreInSync).
func commandNames() map[string]bool {
	names := []string{
		cmdLeft, cmdRight, cmdBol, cmdEol, cmdFirstNonBlank,
		cmdWordFwd, cmdWordBack, cmdWordEnd, cmdRepeatFind, cmdRepeatFindRev,
		cmdDelChar, cmdDelEol, cmdChangeEol, cmdToggleChar, cmdPasteAfter, cmdPasteBefore,
		cmdReplaceChar, cmdSelectRegister,
		cmdInsertHere, cmdInsertAfter, cmdInsertEol, cmdInsertBol,
		cmdVisual, cmdUndo, cmdRedo, cmdDotRepeat,
		cmdSwapEnds, cmdVisDelete, cmdVisChange, cmdVisYank, cmdVisLower, cmdVisUpper, cmdVisToggle,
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
