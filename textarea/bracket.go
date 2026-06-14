package textarea

import "github.com/flexphere/bubbles/internal/vim"

var bracketClose = map[rune]rune{'(': ')', '[': ']', '{': '}'}
var bracketOpen = map[rune]rune{')': '(', ']': '[', '}': '{'}

func isBracket(r rune) bool {
	_, o := bracketClose[r]
	_, c := bracketOpen[r]
	return o || c
}

// matchBracket implements %: from the first bracket at or after the cursor on
// the current line, jump to its matching partner (searching the whole buffer
// with nesting).
func (m *Model) matchBracket() {
	line := m.lines[m.row]
	c := m.col
	for c < len(line) && !isBracket(line[c]) {
		c++
	}
	if c >= len(line) {
		return
	}
	ch := line[c]
	if close, ok := bracketClose[ch]; ok {
		if r2, c2, found := m.scanMatch(m.row, c, ch, close, true); found {
			m.moveTo(r2, c2)
		}
		return
	}
	open := bracketOpen[ch]
	if r2, c2, found := m.scanMatch(m.row, c, ch, open, false); found {
		m.moveTo(r2, c2)
	}
}

// scanMatch walks the buffer from (row,col) counting nesting: inc raises the
// depth, dec lowers it, and the position where depth returns to zero is the
// match. Direction is forward (for an opening bracket) or backward (closing).
func (m *Model) scanMatch(row, col int, inc, dec rune, forward bool) (int, int, bool) {
	depth := 0
	r, c := row, col
	for {
		if c < len(m.lines[r]) {
			switch m.lines[r][c] {
			case inc:
				depth++
			case dec:
				depth--
				if depth == 0 {
					return r, c, true
				}
			}
		}
		var ok bool
		if forward {
			r, c, ok = vim.NextPos(charBuf{m}, r, c)
		} else {
			r, c, ok = vim.PrevPos(charBuf{m}, r, c)
		}
		if !ok {
			return 0, 0, false
		}
	}
}

func (m *Model) moveTo(row, col int) {
	m.row = clamp(row, 0, len(m.lines)-1)
	m.col = col
	m.pref = m.col
	m.clampCursor()
}
