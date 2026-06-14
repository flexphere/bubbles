package textarea

import "github.com/flexphere/bubbles/internal/vim"

// isCaseOp reports whether an operator name is a case-conversion operator.
func isCaseOp(name string) bool {
	return name == vim.CmdUpper || name == vim.CmdLower || name == vim.CmdToggle
}

func caseFn(name string) func(rune) rune {
	switch name {
	case vim.CmdUpper:
		return caseUpper
	case vim.CmdLower:
		return caseLower
	default:
		return vim.ToggleCase
	}
}

// caseCharRange applies fn to the inclusive charwise range, which may span lines.
func (m *Model) caseCharRange(sr, sc, er, ec int, fn func(rune) rune) {
	if sr == er {
		mapRunes(m.lines[sr], sc, ec+1, fn)
		return
	}
	mapRunes(m.lines[sr], sc, len(m.lines[sr]), fn)
	for r := sr + 1; r < er; r++ {
		mapRunes(m.lines[r], 0, len(m.lines[r]), fn)
	}
	mapRunes(m.lines[er], 0, ec+1, fn)
}

// charBuf adapts a multi-line *Model to the shared vim.Buffer.
type charBuf struct{ m *Model }

func (b charBuf) LineCount() int                      { return len(b.m.lines) }
func (b charBuf) Line(row int) []rune                 { return b.m.lines[row] }
func (b charBuf) Cursor() (int, int)                  { return b.m.row, b.m.col }
func (b charBuf) SetCursor(r, c int)                  { b.m.row, b.m.col = r, c }
func (b charBuf) ClampCursor()                        { b.m.clampCursor() }
func (b charBuf) RangeText(sr, sc, er, ec int) string { return b.m.charRangeText(sr, sc, er, ec) }
func (b charBuf) DeleteRange(sr, sc, er, ec int)      { b.m.deleteCharRange(sr, sc, er, ec) }
func (b charBuf) MapRange(sr, sc, er, ec int, fn func(rune) rune) {
	b.m.caseCharRange(sr, sc, er, ec, fn)
}
func (b charBuf) SetSelection(anchorRow, anchorCol, row, col int) {
	if b.m.mode == ModeVisualLine {
		b.m.mode = ModeVisual
	}
	b.m.anchorRow, b.m.anchorCol = anchorRow, anchorCol
	b.m.row, b.m.col = row, col
}
func (b charBuf) EnterInsert()              { b.m.enterInsert() }
func (b charBuf) Registers() *vim.Registers { return &b.m.regs }

// opCharRange applies the named operator (delete / change / yank / upper / lower
// / toggle) to an inclusive charwise range, leaving the cursor at its start, via
// the shared engine.
func (m *Model) opCharRange(name string, sr, sc, er, ec int) {
	vim.ApplyCharOperator(charBuf{m}, name, sr, sc, er, ec)
}

// opLineRange applies the named operator to inclusive whole lines r1..r2.
func (m *Model) opLineRange(name string, r1, r2 int) {
	if isCaseOp(name) {
		fn := caseFn(name)
		lo, hi := clamp(r1, 0, len(m.lines)-1), clamp(r2, 0, len(m.lines)-1)
		for r := lo; r <= hi; r++ {
			mapRunes(m.lines[r], 0, len(m.lines[r]), fn)
		}
		m.row = lo
		m.col = firstNonBlank(m.lines[m.row])
		m.pref = m.col
		m.clampCursor()
		return
	}
	op := vim.OperatorOf(name)
	m.yankLines(r1, r2)
	switch op {
	case vim.OpYank:
		m.row = clamp(r1, 0, len(m.lines)-1)
	case vim.OpDelete:
		m.deleteLines(r1, r2)
	case vim.OpChange:
		m.changeLines(r1, r2)
	}
	m.clampCursor()
}
