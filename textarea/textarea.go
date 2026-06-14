package textarea

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	keyvind "github.com/flexphere/keyvind"
	"github.com/flexphere/keyvind/adapters/teakit"

	"github.com/flexphere/bubbles/internal/vim"
)

// Model is a modal, vim-like multi-line text input. The zero value is not
// usable; construct one with New.
type Model struct {
	lines [][]rune // the buffer; always holds at least one line
	row   int      // cursor line
	col   int      // cursor column (a rune index; may equal len(line) in INSERT)
	pref  int      // preferred column remembered across j/k

	mode      Mode
	anchorRow int // selection anchor (VISUAL / VISUAL LINE)
	anchorCol int

	// regs holds the unnamed and named yank registers (keyvind captures the `"x`
	// register name into Command.Arg).
	regs vim.Registers

	// Marks (m{x} to set, `{x} / '{x} to jump). gv restores lastVisual.
	marks         map[rune]pos
	lastVisual    visualState
	hasLastVisual bool

	// lastFind remembers the most recent f/t/F/T so `;` and `,` can repeat it.
	// (The search char itself is captured by keyvind into Command.Arg.)
	lastFindKind string
	lastFindChar rune

	// Search (/ ?). searchPending is true while typing a pattern at the bottom
	// prompt; lastSearch / lastSearchForward drive n and N.
	searchPending     bool
	searchInput       []rune
	searchForward     bool
	lastSearch        string
	lastSearchForward bool

	// dot-repeat: dot is the last completed change; dotPending/dotKeys/capturing
	// accumulate an in-progress insert session until esc finalizes it.
	dot        dotRecord
	dotPending dotRecord
	dotKeys    []tea.KeyMsg
	capturing  bool

	hist vim.History[snapshot]

	driver    *teakit.Driver
	width     int
	height    int
	offset    int // index of the first visible line
	colOffset int // first visible column (horizontal scroll)
	focused   bool

	// Prompt is drawn to the left of every line (e.g. "│ ").
	Prompt string
	// ShowLineNumbers toggles a left gutter of 1-based line numbers.
	ShowLineNumbers bool
	// ShowMode renders a vim-style mode indicator at the bottom-left, just
	// below the text box.
	ShowMode bool
	// HlSearch highlights all matches of the active search pattern.
	HlSearch bool
	// ShiftWidth is the number of spaces added/removed by >> / << and >/<.
	ShiftWidth int
	// Placeholder is shown when the buffer is empty.
	Placeholder string

	// Base wraps the whole text box (border, padding).
	Base lipgloss.Style
	// TextStyle styles ordinary, unselected text.
	TextStyle lipgloss.Style
	// CursorStyle styles the cell under the cursor.
	CursorStyle lipgloss.Style
	// SelectedStyle styles VISUAL / VISUAL LINE selections.
	SelectedStyle lipgloss.Style
	// SearchStyle styles search matches when HlSearch is on.
	SearchStyle lipgloss.Style
	// LineNumberStyle styles the line-number gutter.
	LineNumberStyle lipgloss.Style
	// PromptStyle styles the per-line Prompt.
	PromptStyle lipgloss.Style
	// PlaceholderStyle styles the Placeholder text.
	PlaceholderStyle lipgloss.Style
}

// New returns a Model ready to use, focused, in NORMAL mode.
func New() Model {
	return Model{
		lines:      [][]rune{{}},
		mode:       ModeNormal,
		hist:       vim.NewHistory[snapshot](maxHistory),
		driver:     teakit.New(buildMatcher()),
		width:      60,
		height:     10,
		focused:    true,
		Prompt:     "",
		ShowMode:   true,
		HlSearch:   true,
		ShiftWidth: 2,

		Base:             lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1),
		TextStyle:        lipgloss.NewStyle(),
		CursorStyle:      lipgloss.NewStyle().Reverse(true),
		SelectedStyle:    lipgloss.NewStyle().Background(lipgloss.Color("63")).Foreground(lipgloss.Color("231")),
		SearchStyle:      lipgloss.NewStyle().Background(lipgloss.Color("220")).Foreground(lipgloss.Color("16")),
		LineNumberStyle:  lipgloss.NewStyle().Foreground(lipgloss.Color("241")),
		PromptStyle:      lipgloss.NewStyle().Foreground(lipgloss.Color("63")),
		PlaceholderStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("241")),
	}
}

// Init implements tea.Model. The cursor is rendered by this package, so no
// command is needed.
func (m Model) Init() tea.Cmd { return nil }

// Focus directs key input to the model.
func (m *Model) Focus() { m.focused = true }

// Blur stops the model from consuming key input.
func (m *Model) Blur() { m.focused = false }

// Focused reports whether the model is consuming key input.
func (m Model) Focused() bool { return m.focused }

// Mode returns the active editing mode.
func (m Model) Mode() Mode { return m.mode }

// SetSize sets the visible text width and height (in cells/lines).
func (m *Model) SetSize(w, h int) {
	m.width = max(1, w)
	m.height = max(1, h)
	m.scrollToCursor()
}

// Value returns the buffer contents as a newline-joined string.
func (m Model) Value() string {
	parts := make([]string, len(m.lines))
	for i, l := range m.lines {
		parts[i] = string(l)
	}
	return strings.Join(parts, "\n")
}

// SetValue replaces the buffer contents and clamps the cursor.
func (m *Model) SetValue(s string) {
	rows := strings.Split(s, "\n")
	m.lines = make([][]rune, len(rows))
	for i, r := range rows {
		m.lines[i] = []rune(r)
	}
	if len(m.lines) == 0 {
		m.lines = [][]rune{{}}
	}
	m.row = clamp(m.row, 0, len(m.lines)-1)
	m.clampCursor()
	m.scrollToCursor()
}

// Update implements tea.Model. It routes a key message according to the active
// mode: INSERT edits the buffer directly, while NORMAL / VISUAL feed keyvind,
// whose resolved commands this model applies. The returned tea.Cmd, when
// non-nil, MUST be returned from the host's Update so keyvind's ambiguity
// timeout (e.g. g vs gg) can fire.
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if !m.focused {
			return m, nil
		}
		if m.mode == ModeInsert {
			return m.updateInsert(msg)
		}
		if m.searchPending { // typing a / or ? pattern — a component-owned line input
			m.applySearchKey(msg)
			return m, nil
		}
		// Every other NORMAL/VISUAL key (incl. f/r/"/m arguments and esc) goes to
		// keyvind: it captures character arguments into Command.Arg itself, and an
		// esc argument cancels them.
		cmds, tick := m.driver.Update(msg)
		for _, c := range cmds {
			m.apply(c)
		}
		if msg.Type == tea.KeyEsc && m.mode.Visual() {
			m.toNormal() // keyvind doesn't own the component's VISUAL mode
		}
		m.scrollToCursor()
		return m, tick
	default:
		// Non-key messages may carry keyvind's ambiguity timeout.
		cmds, tick := m.driver.Update(msg)
		for _, c := range cmds {
			m.apply(c)
		}
		if len(cmds) > 0 {
			m.scrollToCursor()
		}
		return m, tick
	}
}

// updateInsert handles INSERT mode, where keys edit text directly.
func (m Model) updateInsert(k tea.KeyMsg) (Model, tea.Cmd) {
	m.insertKey(k)
	m.scrollToCursor()
	return m, nil
}

// insertKey applies one INSERT-mode keystroke, capturing it for dot-repeat while
// a capture session is open.
func (m *Model) insertKey(k tea.KeyMsg) {
	if m.capturing && k.Type != tea.KeyEsc {
		m.dotKeys = append(m.dotKeys, k)
	}
	switch k.Type {
	case tea.KeyEsc:
		m.finalizeInsertDot()
		m.toNormal()
		if m.col > 0 {
			m.col--
		}
		m.clampCursor()
	case tea.KeyEnter:
		m.insertNewline()
	case tea.KeyBackspace:
		m.backspace()
	case tea.KeySpace:
		m.insertRune(' ')
	case tea.KeyTab:
		m.insertRune(' ')
		m.insertRune(' ')
	case tea.KeyLeft:
		if m.col > 0 {
			m.col--
			m.pref = m.col
		}
	case tea.KeyRight:
		if m.col < len(m.lines[m.row]) {
			m.col++
			m.pref = m.col
		}
	case tea.KeyUp:
		if m.row > 0 {
			m.row--
			m.col = min(m.pref, len(m.lines[m.row]))
		}
	case tea.KeyDown:
		if m.row < len(m.lines)-1 {
			m.row++
			m.col = min(m.pref, len(m.lines[m.row]))
		}
	case tea.KeyRunes:
		for _, r := range k.Runes {
			m.insertRune(r)
		}
	}
}

// apply dispatches a resolved keyvind command against the buffer.
// argRune extracts the rune from a character argument that keyvind captured into
// Command.Arg (for f/t/F/T, r, ", m/`/'). ok is false when there is no printable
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
		if vim.OperatorOf(c.Operator.Name) != vim.OpYank { // yank does not change the buffer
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
// name was recognised. Operators, text objects, find, repeat-find and dot-repeat
// are handled before this in apply. TestCommandsAreHandled relies on the false
// return to catch a bound command with no case.
func (m *Model) dispatchAction(c keyvind.Command) bool {
	switch c.Target.Name {
	case cmdUndo:
		m.undo()
	case cmdRedo:
		m.redo()
	case cmdLeft, cmdRight, cmdUp, cmdDown, cmdBol, cmdEol, cmdFirstNonBlank,
		cmdWordFwd, cmdWordBack, cmdWordEnd, cmdGotoTop, cmdGotoBottom:
		m.row, m.col = m.motion(c.Target.Name, c.Count)
		m.clampCursor()
		if c.Target.Name != cmdUp && c.Target.Name != cmdDown {
			m.pref = m.col
		}
	case cmdSearchFwd:
		m.searchPending = true
		m.searchForward = true
		m.searchInput = nil
	case cmdSearchBack:
		m.searchPending = true
		m.searchForward = false
		m.searchInput = nil
	case cmdSearchNext:
		m.searchNext()
	case cmdSearchPrev:
		m.searchPrev()
	case cmdSearchWordFwd:
		m.searchWord(true)
	case cmdSearchWordBack:
		m.searchWord(false)
	case cmdMatchBracket:
		m.matchBracket()
	case cmdCenter:
		m.centerView()
	case cmdScrollTop:
		m.scrollTop()
	case cmdScrollBottom:
		m.scrollBottom()
	case cmdScreenTop:
		m.screenTop()
	case cmdScreenMid:
		m.screenMid()
	case cmdScreenBottom:
		m.screenBottom()
	case cmdHalfpageDown:
		m.halfPage(1)
	case cmdHalfpageUp:
		m.halfPage(-1)
	case cmdSetMark:
		if ch, ok := argRune(c); ok && isMarkName(ch) {
			m.setMark(ch)
		}
	case cmdGotoMarkExact:
		if ch, ok := argRune(c); ok {
			m.gotoMark(ch, true)
		}
	case cmdGotoMarkLine:
		if ch, ok := argRune(c); ok {
			m.gotoMark(ch, false)
		}
	case cmdRestoreVisual:
		m.restoreVisual()
	case cmdSelectRegister:
		if ch, ok := argRune(c); ok && vim.IsRegisterName(ch) {
			m.regs.Arm(ch)
		}
	case cmdReplaceChar:
		if ch, ok := argRune(c); ok {
			m.doReplace(ch, c.Count)
		}
	case cmdJoin:
		m.joinLines(c.Count, true)
	case cmdJoinNospace:
		m.joinLines(c.Count, false)
	case cmdVisJoin:
		m.visualJoin()
	case cmdToggleChar:
		m.toggleChars(c.Count)
	case cmdVisLower:
		m.caseSelection(caseLower)
	case cmdVisUpper:
		m.caseSelection(caseUpper)
	case cmdVisToggle:
		m.caseSelection(vim.ToggleCase)
	case cmdVisIndent:
		m.visualIndent(true)
	case cmdVisDedent:
		m.visualIndent(false)
	case cmdDelChar:
		m.deleteCharsOnLine(m.row, m.col, c.Count)
	case cmdDelEol:
		m.deleteToEOL()
	case cmdChangeEol:
		m.deleteToEOL()
		m.enterInsert()
	case cmdPasteAfter:
		m.paste(true)
	case cmdPasteBefore:
		m.paste(false)
	case cmdInsertHere:
		m.enterInsert()
	case cmdInsertAfter:
		if len(m.lines[m.row]) > 0 {
			m.col = min(m.col+1, len(m.lines[m.row]))
		}
		m.enterInsert()
	case cmdInsertEol:
		m.col = len(m.lines[m.row])
		m.enterInsert()
	case cmdInsertBol:
		m.col = firstNonBlank(m.lines[m.row])
		m.enterInsert()
	case cmdOpenBelow:
		m.openLine(m.row + 1)
	case cmdOpenAbove:
		m.openLine(m.row)
	case cmdVisual:
		m.enterVisual(ModeVisual)
	case cmdVisualLine:
		m.enterVisual(ModeVisualLine)
	case cmdSwapEnds:
		m.anchorRow, m.row = m.row, m.anchorRow
		m.anchorCol, m.col = m.col, m.anchorCol
		m.clampCursor()
	case cmdToVisualChar:
		m.mode = ModeVisual
	case cmdToVisualLine:
		m.mode = ModeVisualLine
	case cmdVisDelete:
		m.visualOperate(vim.OpDelete)
	case cmdVisChange:
		m.visualOperate(vim.OpChange)
	case cmdVisYank:
		m.visualOperate(vim.OpYank)
	default:
		return false
	}
	return true
}

// motion resolves a motion target name + count into a cursor position.
func (m *Model) motion(name string, count int) (int, int) {
	r, c := m.row, m.col
	line := m.lines[r]
	switch name {
	case cmdLeft:
		c = max(0, c-count)
	case cmdRight:
		c += count
	case cmdUp:
		r = max(0, r-count)
		c = min(m.pref, len(m.lines[r]))
	case cmdDown:
		r = min(len(m.lines)-1, r+count)
		c = min(m.pref, len(m.lines[r]))
	case cmdBol:
		c = 0
	case cmdEol:
		c = len(line)
	case cmdFirstNonBlank:
		c = firstNonBlank(line)
	case cmdWordFwd:
		for i := 0; i < count; i++ {
			r, c = vim.WordForward(charBuf{m}, r, c)
		}
	case cmdWordBack:
		for i := 0; i < count; i++ {
			r, c = vim.WordBackward(charBuf{m}, r, c)
		}
	case cmdWordEnd:
		for i := 0; i < count; i++ {
			r, c = vim.WordEnd(charBuf{m}, r, c)
		}
	case cmdGotoTop:
		r = 0
		c = firstNonBlank(m.lines[r])
	case cmdGotoBottom:
		r = len(m.lines) - 1
		c = firstNonBlank(m.lines[r])
	}
	return r, c
}

// applyOperator handles operator+motion and doubled (linewise) operators.
func (m *Model) applyOperator(c keyvind.Command) {
	if c.Operator.Name == cmdIndent || c.Operator.Name == cmdDedent {
		m.indentOperator(c, c.Operator.Name == cmdIndent)
		return
	}
	name := c.Operator.Name
	target := c.Target.Name
	if vim.IsTextObject(target) { // diw, ci", yi(, gUiw…
		m.operateTextObject(name, target)
		return
	}
	if c.Linewise || isLineMotion(target) {
		r1, r2 := m.lineSpan(c)
		m.opLineRange(name, r1, r2)
		return
	}

	// Charwise. For a demo we keep the edit on the cursor line: a motion that
	// leaves the line collapses to that line's start or end.
	//
	// vim special case: "cw" acts like "ce" — it changes to the end of the word
	// without swallowing the trailing whitespace.
	if name == vim.CmdChange && target == cmdWordFwd {
		target = cmdWordEnd
	}
	fromR, fromC := m.row, m.col
	toR, toC := m.motion(target, c.Count)
	if toR != fromR {
		toR = fromR
		if toR < fromR {
			toC = 0
		} else {
			toC = len(m.lines[fromR])
		}
	}
	lo, hi := fromC, toC
	if lo > hi {
		lo, hi = hi, lo
	}
	if target == cmdWordEnd { // inclusive
		hi = min(hi+1, len(m.lines[fromR]))
	}
	if lo >= hi {
		return
	}
	m.opCharRange(name, fromR, lo, fromR, hi-1) // hi is exclusive here
}

func (m Model) lineSpan(c keyvind.Command) (int, int) {
	r := m.row
	last := len(m.lines) - 1
	if c.Linewise {
		return r, clamp(r+c.Count-1, 0, last)
	}
	switch c.Target.Name {
	case cmdDown:
		return r, clamp(r+c.Count, 0, last)
	case cmdUp:
		return clamp(r-c.Count, 0, last), r
	case cmdGotoBottom:
		return r, last
	case cmdGotoTop:
		return 0, r
	}
	return r, r
}
