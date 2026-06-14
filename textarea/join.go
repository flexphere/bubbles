package textarea

// joinLines implements J / gJ: join the current line with the following ones.
// count<=2 joins one following line; 3J joins three lines, etc. With withSpace
// (J), the joined-in line's leading whitespace is dropped and a single space is
// inserted unless the current line already ends in a space. gJ joins verbatim.
// The cursor lands at the first join column.
func (m *Model) joinLines(count int, withSpace bool) {
	joins := count - 1
	if joins < 1 {
		joins = 1
	}
	firstCol := -1
	for i := 0; i < joins; i++ {
		if m.row+1 >= len(m.lines) {
			break
		}
		cur := m.lines[m.row]
		next := m.lines[m.row+1]
		if withSpace {
			next = trimLeadingSpace(next)
		}
		col := len(cur)
		joined := append([]rune{}, cur...)
		if withSpace && len(cur) > 0 && len(next) > 0 && cur[len(cur)-1] != ' ' {
			joined = append(joined, ' ')
		}
		joined = append(joined, next...)
		m.lines[m.row] = joined
		m.lines = removeLine(m.lines, m.row+1)
		if firstCol < 0 {
			firstCol = col
		}
	}
	if firstCol >= 0 {
		m.col = firstCol
	}
	m.clampCursor()
}

// visualJoin joins every selected line (VISUAL J), then returns to NORMAL.
func (m *Model) visualJoin() {
	r1, r2 := min(m.anchorRow, m.row), max(m.anchorRow, m.row)
	m.row = clamp(r1, 0, len(m.lines)-1)
	m.joinLines(r2-r1+1, true)
	m.toNormal()
}

func trimLeadingSpace(line []rune) []rune {
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		n++
	}
	return append([]rune{}, line[n:]...)
}
