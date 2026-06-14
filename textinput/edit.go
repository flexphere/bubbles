package textinput

import (
	tea "github.com/charmbracelet/bubbletea"

	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// charBuf adapts a single-line *Model to the shared vim.Buffer (row is always 0).
type charBuf struct{ m *Model }

func (b charBuf) LineCount() int     { return 1 }
func (b charBuf) Line(int) []rune    { return b.m.chars }
func (b charBuf) Cursor() (int, int) { return 0, b.m.col }
func (b charBuf) SetCursor(_, c int) { b.m.col = c }
func (b charBuf) ClampCursor()       { b.m.clampCursor() }
func (b charBuf) RangeText(_, sc, _, ec int) string {
	return string(b.m.chars[sc : ec+1])
}
func (b charBuf) DeleteRange(_, sc, _, ec int) { b.m.chars = spliceOut(b.m.chars, sc, ec+1) }
func (b charBuf) MapRange(_, sc, _, ec int, fn func(rune) rune) {
	mapRunes(b.m.chars, sc, ec+1, fn)
}
func (b charBuf) SetSelection(_, anchorCol, _, col int) { b.m.anchor, b.m.col = anchorCol, col }
func (b charBuf) EnterInsert()                          { b.m.enterInsert() }
func (b charBuf) Registers() *vim.Registers             { return &b.m.regs }

func mutatingAction(name string) bool {
	switch name {
	case cmdDelChar, cmdDelEol, cmdChangeEol, cmdToggleChar, cmdPasteAfter, cmdPasteBefore,
		cmdInsertHere, cmdInsertAfter, cmdInsertEol, cmdInsertBol,
		cmdVisDelete, cmdVisChange, cmdVisLower, cmdVisUpper, cmdVisToggle:
		return true
	}
	return false
}

// ---- mode transitions -------------------------------------------------------

func (m *Model) enterInsert() {
	m.mode = ModeInsert
	m.driver.Matcher().SetMode("normal")
}

func (m *Model) toNormal() {
	m.mode = ModeNormal
	m.driver.Matcher().SetMode("normal")
	m.clampCursor()
}

func (m *Model) enterVisual() {
	m.mode = ModeVisual
	m.anchor = m.col
	m.driver.Matcher().SetMode("visual")
}

func (m *Model) clampCursor() {
	maxCol := len(m.chars)
	if m.mode != ModeInsert {
		maxCol = max(0, maxCol-1)
	}
	m.col = clamp(m.col, 0, maxCol)
}

// ---- INSERT mode ------------------------------------------------------------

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
	case tea.KeyBackspace:
		if m.col > 0 {
			m.chars = spliceOut(m.chars, m.col-1, m.col)
			m.col--
		}
	case tea.KeySpace:
		m.insertRune(' ')
	case tea.KeyLeft:
		if m.col > 0 {
			m.col--
		}
	case tea.KeyRight:
		if m.col < len(m.chars) {
			m.col++
		}
	case tea.KeyRunes:
		for _, r := range k.Runes {
			m.insertRune(r)
		}
	}
}

func (m *Model) insertRune(r rune) {
	c := clamp(m.col, 0, len(m.chars))
	out := make([]rune, 0, len(m.chars)+1)
	out = append(out, m.chars[:c]...)
	out = append(out, r)
	out = append(out, m.chars[c:]...)
	m.chars = out
	m.col = c + 1
}

// ---- NORMAL-mode edits ------------------------------------------------------

func (m *Model) deleteChars(col, n int) {
	if len(m.chars) == 0 {
		return
	}
	hi := min(col+n, len(m.chars))
	m.regs.Yank(string(m.chars[col:hi]), false)
	m.chars = spliceOut(m.chars, col, hi)
	m.clampCursor()
}

func (m *Model) deleteToEOL() {
	if m.col < len(m.chars) {
		m.regs.Yank(string(m.chars[m.col:]), false)
		m.chars = append([]rune{}, m.chars[:m.col]...)
	}
	m.clampCursor()
}

func (m *Model) toggleChars(count int) {
	if len(m.chars) == 0 {
		return
	}
	end := min(m.col+count, len(m.chars))
	for i := m.col; i < end; i++ {
		m.chars[i] = vim.ToggleCase(m.chars[i])
	}
	m.col = clamp(end, 0, len(m.chars)-1)
	m.clampCursor()
}

func (m *Model) paste(after bool) {
	text, _ := m.regs.Read()
	if text == "" {
		return
	}
	ins := []rune(text)
	at := m.col
	if after && len(m.chars) > 0 {
		at = min(m.col+1, len(m.chars))
	}
	out := make([]rune, 0, len(m.chars)+len(ins))
	out = append(out, m.chars[:at]...)
	out = append(out, ins...)
	out = append(out, m.chars[at:]...)
	m.chars = out
	m.col = max(0, at+len(ins)-1)
	m.clampCursor()
}

// applyOperator handles operator+motion, operator+text-object (diw, ci", gUiw),
// and doubled (whole-field) operators.
func (m *Model) applyOperator(c keyvind.Command) {
	name := c.Operator.Name
	if vim.IsTextObject(c.Target.Name) { // diw, ci", yi(, gUiw…
		m.operateTextObject(name, c.Target.Name)
		return
	}
	if c.Linewise { // dd / cc / yy / gUgU act on the whole field
		m.opWholeField(name)
		return
	}
	if name == vim.CmdChange && c.Target.Name == cmdWordFwd { // cw acts like ce
		c.Target = &keyvind.Binding{Keys: c.Target.Keys, Name: cmdWordEnd}
	}
	from := m.col
	to := m.motion(c.Target.Name, c.Count)
	lo, hi := from, to
	if lo > hi {
		lo, hi = hi, lo
	}
	if c.Target.Name == cmdWordEnd { // inclusive
		hi = min(hi+1, len(m.chars))
	}
	if lo >= hi {
		return
	}
	m.opRange(name, lo, hi-1) // hi exclusive -> inclusive
}

// opWholeField applies a doubled operator (dd/cc/yy/gUgU) to the entire field.
func (m *Model) opWholeField(name string) {
	if fn, ok := vim.CaseFor(name); ok {
		mapRunes(m.chars, 0, len(m.chars), fn)
		m.col = 0
		m.clampCursor()
		return
	}
	m.regs.Yank(string(m.chars), false)
	switch vim.OperatorOf(name) {
	case vim.OpYank:
		m.col = 0
	case vim.OpDelete:
		m.chars = nil
		m.col = 0
	case vim.OpChange:
		m.chars = nil
		m.col = 0
		m.enterInsert()
	}
	m.clampCursor()
}

// opRange applies an operator (delete / change / yank / upper / lower / toggle)
// to the inclusive column range [lo,hi] via the shared engine.
func (m *Model) opRange(name string, lo, hi int) {
	vim.ApplyCharOperator(charBuf{m}, name, 0, lo, 0, hi)
}

// operateTextObject applies a normal-mode operator to the named object around
// the cursor (diw, ci", yi(, gUiw…).
func (m *Model) operateTextObject(opName, objName string) {
	vim.OperateTextObject(charBuf{m}, opName, objName)
}

// selectTextObject sets the VISUAL selection to the named object around the
// cursor (viw, vi"…).
func (m *Model) selectTextObject(name string) {
	vim.SelectTextObject(charBuf{m}, name)
}

// mapRunes applies fn to chars[lo:hi] in place.
func mapRunes(chars []rune, lo, hi int, fn func(rune) rune) {
	lo, hi = clamp(lo, 0, len(chars)), clamp(hi, 0, len(chars))
	for i := lo; i < hi; i++ {
		chars[i] = fn(chars[i])
	}
}

// ---- VISUAL-mode edits ------------------------------------------------------

func (m Model) selRange() (int, int) {
	lo, hi := m.anchor, m.col
	if lo > hi {
		lo, hi = hi, lo
	}
	return lo, hi
}

func (m *Model) visualOperate(name string) {
	lo, hi := m.selRange()
	if len(m.chars) == 0 {
		m.toNormal()
		return
	}
	hi = min(hi, len(m.chars)-1)
	m.regs.Yank(string(m.chars[lo:hi+1]), false)
	switch vim.OperatorOf(name) {
	case vim.OpYank:
		m.col = lo
		m.toNormal()
	case vim.OpDelete:
		m.chars = spliceOut(m.chars, lo, hi+1)
		m.col = lo
		m.toNormal()
	case vim.OpChange:
		m.chars = spliceOut(m.chars, lo, hi+1)
		m.col = lo
		m.enterInsert()
	}
	m.clampCursor()
}

// caseSelection applies fn to every selected rune (VISUAL u/U/~), then returns
// to NORMAL with the cursor at the selection start.
func (m *Model) caseSelection(fn func(rune) rune) {
	if len(m.chars) == 0 {
		m.toNormal()
		return
	}
	lo, hi := m.selRange()
	hi = min(hi, len(m.chars)-1)
	mapRunes(m.chars, lo, hi+1, fn)
	m.col = lo
	m.toNormal()
}

// replaceSelection overwrites every selected character with r (VISUAL r).
func (m *Model) replaceSelection(r rune) {
	if len(m.chars) == 0 {
		m.toNormal()
		return
	}
	lo, hi := m.selRange()
	hi = min(hi, len(m.chars)-1)
	for i := lo; i <= hi; i++ {
		m.chars[i] = r
	}
	m.col = lo
	m.toNormal()
}

// ---- replace (r) / register (") --------------------------------------------

// replaceRunAt overwrites count characters from the cursor with r.
func (m *Model) replaceRunAt(r rune, count int) {
	end := min(m.col+count, len(m.chars))
	for i := m.col; i < end; i++ {
		m.chars[i] = r
	}
	m.col = clamp(end, 0, len(m.chars)-1)
	m.clampCursor()
}

// ---- undo / redo ------------------------------------------------------------

func (m Model) capture() snap {
	return snap{chars: append([]rune(nil), m.chars...), col: m.col}
}

func (m *Model) pushUndo() { m.hist.Push(m.capture()) }

func (m *Model) restore(s snap) {
	m.chars, m.col = append([]rune(nil), s.chars...), s.col
	m.clampCursor()
}

func (m *Model) undo() {
	if s, ok := m.hist.Undo(m.capture()); ok {
		m.restore(s)
	}
}

func (m *Model) redo() {
	if s, ok := m.hist.Redo(m.capture()); ok {
		m.restore(s)
	}
}

// ---- helpers ----------------------------------------------------------------

func spliceOut(chars []rune, lo, hi int) []rune {
	lo, hi = clamp(lo, 0, len(chars)), clamp(hi, 0, len(chars))
	if lo >= hi {
		return chars
	}
	out := make([]rune, 0, len(chars)-(hi-lo))
	out = append(out, chars[:lo]...)
	out = append(out, chars[hi:]...)
	return out
}
