package textarea

// visualState snapshots a selection so gv can restore it.
type visualState struct {
	anchorRow, anchorCol int
	row, col             int
	mode                 Mode
}

// setMark stores a mark at the cursor (the name is keyvind's captured arg).
func (m *Model) setMark(r rune) {
	if m.marks == nil {
		m.marks = map[rune]pos{}
	}
	m.marks[r] = pos{m.row, m.col}
}

// gotoMark jumps to mark r: to its exact column when exact, else the first
// non-blank of its line. Unknown marks are a no-op.
func (m *Model) gotoMark(r rune, exact bool) {
	p, ok := m.marks[r]
	if !ok {
		return
	}
	m.row = clamp(p.row, 0, len(m.lines)-1)
	if exact {
		m.col = p.col
	} else {
		m.col = firstNonBlank(m.lines[m.row])
	}
	m.pref = m.col
	m.clampCursor()
}

func isMarkName(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

// restoreVisual implements gv: re-enter the last visual selection.
func (m *Model) restoreVisual() {
	if !m.hasLastVisual {
		return
	}
	v := m.lastVisual
	m.mode = v.mode
	m.anchorRow, m.anchorCol = v.anchorRow, v.anchorCol
	m.row, m.col = clamp(v.row, 0, len(m.lines)-1), v.col
	m.driver.Matcher().SetMode("visual")
	m.clampCursor()
}
