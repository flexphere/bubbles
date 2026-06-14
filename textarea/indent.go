package textarea

import (
	"strings"

	keyvind "github.com/flexphere/keyvind"
)

func (m Model) shiftWidth() int {
	if m.ShiftWidth > 0 {
		return m.ShiftWidth
	}
	return 2
}

// shiftLines indents or dedents rows r1..r2 by one shiftwidth. Empty lines are
// left untouched (as in vim).
func (m *Model) shiftLines(r1, r2 int, indent bool) {
	r1, r2 = clamp(r1, 0, len(m.lines)-1), clamp(r2, 0, len(m.lines)-1)
	sw := m.shiftWidth()
	for r := r1; r <= r2; r++ {
		if indent {
			if len(m.lines[r]) == 0 {
				continue
			}
			m.lines[r] = append([]rune(strings.Repeat(" ", sw)), m.lines[r]...)
		} else {
			m.lines[r] = dedentLine(m.lines[r], sw)
		}
	}
	m.row = clamp(r1, 0, len(m.lines)-1)
	m.col = firstNonBlank(m.lines[m.row])
	m.pref = m.col
	m.clampCursor()
}

// indentOperator handles the NORMAL operator forms: >> << (doubled), >j >G
// (line motions) and >w etc. (the current line). Indenting is always linewise.
func (m *Model) indentOperator(c keyvind.Command, indent bool) {
	r1, r2 := m.lineSpan(c)
	m.shiftLines(r1, r2, indent)
}

// visualIndent handles VISUAL > and <, shifting every selected line.
func (m *Model) visualIndent(indent bool) {
	m.pushUndo()
	r1, r2 := min(m.anchorRow, m.row), max(m.anchorRow, m.row)
	m.shiftLines(r1, r2, indent)
	m.toNormal()
}

// dedentLine removes up to sw leading spaces from line.
func dedentLine(line []rune, sw int) []rune {
	n := 0
	for n < len(line) && n < sw && line[n] == ' ' {
		n++
	}
	return append([]rune{}, line[n:]...)
}
