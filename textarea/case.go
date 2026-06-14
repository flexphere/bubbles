package textarea

import (
	"unicode"

	"github.com/flexphere/bubbles/internal/vim"
)

func caseLower(r rune) rune { return unicode.ToLower(r) }
func caseUpper(r rune) rune { return unicode.ToUpper(r) }

// toggleChars implements `~`: flip the case of count characters from the cursor
// and advance the cursor past them (vim's behavior).
func (m *Model) toggleChars(count int) {
	line := m.lines[m.row]
	if len(line) == 0 {
		return
	}
	end := min(m.col+count, len(line))
	for i := m.col; i < end; i++ {
		line[i] = vim.ToggleCase(line[i])
	}
	m.col = clamp(end, 0, len(line)-1)
	m.clampCursor()
}

// caseSelection applies fn to every selected rune (VISUAL u/U/~), then returns
// to NORMAL mode with the cursor at the selection start.
func (m *Model) caseSelection(fn func(rune) rune) {
	m.pushUndo()
	if m.mode == ModeVisualLine {
		r1, r2 := min(m.anchorRow, m.row), max(m.anchorRow, m.row)
		for r := r1; r <= r2; r++ {
			mapRunes(m.lines[r], 0, len(m.lines[r]), fn)
		}
		m.row, m.col = clamp(r1, 0, len(m.lines)-1), 0
		m.toNormal()
		return
	}
	sr, sc, er, ec := m.selOrdered()
	m.caseCharRange(sr, sc, er, ec, fn)
	m.row, m.col = sr, sc
	m.toNormal()
}

// mapRunes applies fn to line[lo:hi] in place.
func mapRunes(line []rune, lo, hi int, fn func(rune) rune) {
	lo, hi = clamp(lo, 0, len(line)), clamp(hi, 0, len(line))
	for i := lo; i < hi; i++ {
		line[i] = fn(line[i])
	}
}
