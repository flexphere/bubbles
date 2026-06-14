package textarea

// maxHistory caps the undo/redo depth so the buffers cannot grow without bound.
const maxHistory = 500

// snapshot is an immutable copy of the buffer and cursor at one point in time.
type snapshot struct {
	lines [][]rune
	row   int
	col   int
}

// captures the current buffer/cursor as a deep copy.
func (m Model) capture() snapshot {
	ls := make([][]rune, len(m.lines))
	for i, l := range m.lines {
		ls[i] = append([]rune(nil), l...)
	}
	return snapshot{lines: ls, row: m.row, col: m.col}
}

func (m *Model) restore(s snapshot) {
	ls := make([][]rune, len(s.lines))
	for i, l := range s.lines {
		ls[i] = append([]rune(nil), l...)
	}
	m.lines = ls
	m.row, m.col = s.row, s.col
}

// pushUndo records the current state as a new undo point and clears the redo
// stack. It is called once at the start of a change (vim-like granularity: an
// insert session i…esc, or a single normal-mode edit, is one undo unit).
func (m *Model) pushUndo() { m.hist.Push(m.capture()) }

func (m *Model) undo() {
	if s, ok := m.hist.Undo(m.capture()); ok {
		m.restore(s)
		m.clampCursor()
	}
}

func (m *Model) redo() {
	if s, ok := m.hist.Redo(m.capture()); ok {
		m.restore(s)
		m.clampCursor()
	}
}

// mutatingAction reports whether a (non-operator) action changes the buffer and
// should therefore open a new undo unit. Pure motions, mode toggles and yank do
// not.
func mutatingAction(name string) bool {
	switch name {
	case cmdDelChar, cmdDelEol, cmdChangeEol, cmdToggleChar,
		cmdJoin, cmdJoinNospace, cmdVisJoin,
		cmdPasteAfter, cmdPasteBefore,
		cmdInsertHere, cmdInsertAfter, cmdInsertEol, cmdInsertBol,
		cmdOpenBelow, cmdOpenAbove,
		cmdVisDelete, cmdVisChange:
		return true
	}
	return false
}
