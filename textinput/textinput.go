// Package textinput is a single-line text input for bubbletea with vim-like
// modal editing (NORMAL / INSERT / VISUAL). It is the single-line sibling of
// github.com/flexphere/bubbles/textarea and shares buffer-agnostic primitives
// (rune classes, registers) via internal/vim. The vim grammar is resolved by
// keyvind through the teakit adapter.
//
// Implemented: motions (h l 0 $ ^ w b e), character search (f t F T ; ,),
// charwise operators (d/c/y), text objects (diw, ci", viw…), case operators
// (gU/gu/g~ and VISUAL u/U/~), x D C r ~ p P, insert entry (i a A I), VISUAL,
// registers, undo/redo and dot-repeat. Not (yet): `/` search and marks.
package textinput

import (
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	keyvind "github.com/flexphere/keyvind"
	"github.com/flexphere/keyvind/adapters/teakit"

	"github.com/flexphere/bubbles/internal/vim"
)

// Mode is the active editing mode. It aliases the shared vim.Mode; the
// single-line input never enters ModeVisualLine.
type Mode = vim.Mode

// The editing modes (re-exported from the shared vim package). There is no
// VISUAL LINE — the input is a single line.
const (
	ModeNormal = vim.ModeNormal
	ModeInsert = vim.ModeInsert
	ModeVisual = vim.ModeVisual
)

// Model is a single-line, vim-like text input. Construct one with New.
type Model struct {
	chars  []rune
	col    int
	anchor int // VISUAL selection anchor
	mode   Mode

	regs vim.Registers

	// lastFind remembers the last f/t/F/T so ; and , can repeat it. (The search
	// char itself is captured by keyvind into Command.Arg.)
	lastFindKind string
	lastFindChar rune

	// dot-repeat (.) records the last change and replays it.
	dot        dotRecord
	dotPending dotRecord
	dotKeys    []tea.KeyMsg
	capturing  bool

	driver *teakit.Driver
	hist   vim.History[snap]

	width   int // visible cells (horizontal scroll window)
	offset  int // first visible column
	focused bool

	// Prompt is drawn to the left of the field (e.g. "> ").
	Prompt string
	// Placeholder is shown when the field is empty.
	Placeholder string

	// Base wraps the field (border, padding).
	Base lipgloss.Style
	// TextStyle styles ordinary text.
	TextStyle lipgloss.Style
	// CursorStyle styles the cell under the cursor.
	CursorStyle lipgloss.Style
	// SelectedStyle styles the VISUAL selection.
	SelectedStyle lipgloss.Style
	// PromptStyle styles the Prompt.
	PromptStyle lipgloss.Style
	// PlaceholderStyle styles the Placeholder.
	PlaceholderStyle lipgloss.Style
}

type snap struct {
	chars []rune
	col   int
}

// New returns a Model ready to use, focused, in NORMAL mode.
func New() Model {
	return Model{
		mode:    ModeNormal,
		driver:  teakit.New(buildMatcher()),
		width:   20,
		focused: true,

		Base:             lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1),
		TextStyle:        lipgloss.NewStyle(),
		CursorStyle:      lipgloss.NewStyle().Reverse(true),
		SelectedStyle:    lipgloss.NewStyle().Background(lipgloss.Color("63")).Foreground(lipgloss.Color("231")),
		PromptStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("63")),
		PlaceholderStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("241")),
	}
}

// Init implements tea.Model. The cursor is rendered by this package.
func (m Model) Init() tea.Cmd { return nil }

// Focus directs key input to the model.
func (m *Model) Focus() { m.focused = true }

// Blur stops the model from consuming key input.
func (m *Model) Blur() { m.focused = false }

// Focused reports whether the model is consuming key input.
func (m Model) Focused() bool { return m.focused }

// Mode returns the active editing mode.
func (m Model) Mode() Mode { return m.mode }

// Value returns the field contents.
func (m Model) Value() string { return string(m.chars) }

// SetValue replaces the field contents and clamps the cursor.
func (m *Model) SetValue(s string) {
	m.chars = []rune(s)
	m.clampCursor()
	m.scrollToCursor()
}

// SetWidth sets the visible cell width (the horizontal scroll window).
func (m *Model) SetWidth(w int) {
	m.width = max(1, w)
	m.scrollToCursor()
}

// scrollToCursor shifts the visible window so the cursor stays in view.
func (m *Model) scrollToCursor() {
	if m.width <= 0 {
		return
	}
	if m.col < m.offset {
		m.offset = m.col
	}
	if m.col >= m.offset+m.width {
		m.offset = m.col - m.width + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if !m.focused {
		return m, nil
	}
	if m.mode == ModeInsert {
		m.insertKey(k)
		m.scrollToCursor()
		return m, nil
	}
	// Every NORMAL/VISUAL key (incl. f/r/" arguments and esc) goes to keyvind:
	// it captures character arguments itself and an esc argument cancels them.
	cmds, tick := m.driver.Update(k)
	for _, c := range cmds {
		m.apply(c)
	}
	if k.Type == tea.KeyEsc && m.mode.Visual() {
		m.toNormal() // keyvind doesn't own the component's VISUAL mode
	}
	m.scrollToCursor()
	return m, tick
}

// apply dispatches a resolved keyvind command.
func (m *Model) apply(c keyvind.Command) {
	if vim.IsFindKind(c.Target.Name) { // f/t/F/T: keyvind captured the char in c.Arg
		if ch, ok := argRune(c); ok {
			m.executeFind(c, c.Target.Name, ch, m.col)
		}
		return
	}
	if c.Target.Name == cmdRepeatFind || c.Target.Name == cmdRepeatFindRev {
		m.repeatFind(c)
		return
	}
	if c.Operator != nil {
		if vim.OperatorOf(c.Operator.Name) != vim.OpYank {
			m.pushUndo()
		}
		m.applyOperator(c)
		m.recordDotForCommand(c)
		return
	}
	if vim.IsTextObject(c.Target.Name) { // standalone text object (VISUAL: viw, vi"…)
		m.selectTextObject(c.Target.Name)
		return
	}
	if c.Target.Name == cmdDotRepeat {
		m.repeatDot()
		return
	}
	if mutatingAction(c.Target.Name) {
		m.pushUndo()
	}
	m.dispatchAction(c)
	m.recordDotForCommand(c)
}

// dispatchAction runs a NORMAL/VISUAL action or motion and reports whether the
// name was recognised. Operators, text objects, find and dot-repeat are handled
// before this in apply; everything else is here. TestCommandsAreHandled relies
// on the false return to catch a bound command with no case.
func (m *Model) dispatchAction(c keyvind.Command) bool {
	switch c.Target.Name {
	case cmdLeft, cmdRight, cmdBol, cmdEol, cmdFirstNonBlank, cmdWordFwd, cmdWordBack, cmdWordEnd:
		m.col = m.motion(c.Target.Name, c.Count)
		m.clampCursor()
	case cmdDelChar:
		m.deleteChars(m.col, c.Count)
	case cmdDelEol:
		m.deleteToEOL()
	case cmdChangeEol:
		m.deleteToEOL()
		m.enterInsert()
	case cmdToggleChar:
		m.toggleChars(c.Count)
	case cmdPasteAfter:
		m.paste(true)
	case cmdPasteBefore:
		m.paste(false)
	case cmdReplaceChar:
		if ch, ok := argRune(c); ok && len(m.chars) > 0 {
			m.pushUndo()
			if m.mode.Visual() {
				m.replaceSelection(ch)
			} else {
				m.replaceRunAt(ch, c.Count)
				m.dot = dotRecord{kind: dotReplace, char: ch, count: c.Count}
			}
		}
	case cmdSelectRegister:
		if ch, ok := argRune(c); ok && vim.IsRegisterName(ch) {
			m.regs.Arm(ch)
		}
	case cmdInsertHere:
		m.enterInsert()
	case cmdInsertAfter:
		if len(m.chars) > 0 {
			m.col = min(m.col+1, len(m.chars))
		}
		m.enterInsert()
	case cmdInsertEol:
		m.col = len(m.chars)
		m.enterInsert()
	case cmdInsertBol:
		m.col = firstNonBlank(m.chars)
		m.enterInsert()
	case cmdVisual:
		m.enterVisual()
	case cmdSwapEnds:
		m.anchor, m.col = m.col, m.anchor
		m.clampCursor()
	case cmdVisDelete:
		m.visualOperate(vim.CmdDelete)
	case cmdVisChange:
		m.visualOperate(vim.CmdChange)
	case cmdVisYank:
		m.visualOperate(vim.CmdYank)
	case cmdVisLower:
		m.caseSelection(unicode.ToLower)
	case cmdVisUpper:
		m.caseSelection(unicode.ToUpper)
	case cmdVisToggle:
		m.caseSelection(vim.ToggleCase)
	case cmdUndo:
		m.undo()
	case cmdRedo:
		m.redo()
	default:
		return false
	}
	return true
}

// motion resolves a motion name + count into a column.
func (m *Model) motion(name string, count int) int {
	c := m.col
	switch name {
	case cmdLeft:
		c = max(0, c-count)
	case cmdRight:
		c += count
	case cmdBol:
		c = 0
	case cmdEol:
		c = len(m.chars)
	case cmdFirstNonBlank:
		c = firstNonBlank(m.chars)
	case cmdWordFwd:
		for i := 0; i < count; i++ {
			_, c = vim.WordForward(charBuf{m}, 0, c)
		}
	case cmdWordBack:
		for i := 0; i < count; i++ {
			_, c = vim.WordBackward(charBuf{m}, 0, c)
		}
	case cmdWordEnd:
		for i := 0; i < count; i++ {
			_, c = vim.WordEnd(charBuf{m}, 0, c)
		}
	}
	return c
}

// View renders the visible window of the field (with horizontal scrolling),
// drawing the cursor and any VISUAL selection inside the Base box.
func (m Model) View() string {
	// Base.Width sets the content width *including* padding, so add the padding
	// frame to keep exactly m.width text cells visible on one line.
	width := lipgloss.Width(m.Prompt) + m.width + m.Base.GetHorizontalPadding()

	var b strings.Builder
	if m.Prompt != "" {
		b.WriteString(m.PromptStyle.Render(m.Prompt))
	}
	if len(m.chars) == 0 && m.Placeholder != "" {
		if m.focused {
			b.WriteString(m.CursorStyle.Render(" "))
		}
		b.WriteString(m.PlaceholderStyle.Render(m.Placeholder))
		return m.Base.Width(width).Render(b.String())
	}
	end := min(m.offset+m.width, len(m.chars))
	for c := m.offset; c < end; c++ {
		b.WriteString(m.cellStyle(c).Render(string(m.chars[c])))
	}
	if m.focused && m.col >= len(m.chars) && m.col < m.offset+m.width {
		b.WriteString(m.CursorStyle.Render(" "))
	}
	return m.Base.Width(width).Render(b.String())
}

func (m Model) cellStyle(c int) lipgloss.Style {
	if m.focused && m.col == c {
		return m.CursorStyle
	}
	if m.mode == ModeVisual {
		lo, hi := m.selRange()
		if c >= lo && c <= hi {
			return m.SelectedStyle
		}
	}
	return m.TextStyle
}

// firstNonBlank delegates to the shared helper; word motions run through the
// shared vim.WordForward / vim.WordBackward / vim.WordEnd on the charBuf adapter
// (see Model.motion).
func firstNonBlank(chars []rune) int { return vim.FirstNonBlank(chars) }

// argRune extracts the rune from a character argument that keyvind captured
// into Command.Arg (for f/t/F/T, r, "). ok is false when there is no printable
// argument.
func argRune(c keyvind.Command) (rune, bool) {
	if !c.HasArg {
		return 0, false
	}
	switch {
	case c.Arg.Name == "space":
		return ' ', true
	case c.Arg.Name == "" && c.Arg.Rune != 0:
		return c.Arg.Rune, true
	}
	return 0, false
}

// clamp confines v to [lo, hi]. lo is kept for a general clamp API even though
// current callers always pass 0.
//
//nolint:unparam
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
