package vim

// LineReader is the read-only line view that word motions and position stepping
// need. Buffer embeds it, so any component buffer is a LineReader too.
type LineReader interface {
	LineCount() int
	Line(row int) []rune
}

// FirstNonBlank returns the column of the first non-whitespace rune in line, or
// 0 for a blank line.
func FirstNonBlank(line []rune) int {
	for i, r := range line {
		if ClassOf(r) != ClassSpace {
			return i
		}
	}
	return 0
}

// classAt reports the word-motion class at (row, col) on b. Positions at or past
// the end of a line (the virtual end-of-line slot) count as whitespace so word
// runs do not bleed across line breaks.
func classAt(b LineReader, row, col int) Class {
	if row < 0 || row >= b.LineCount() {
		return ClassSpace
	}
	line := b.Line(row)
	if col < 0 || col >= len(line) {
		return ClassSpace
	}
	return ClassOf(line[col])
}

// NextPos advances one buffer position, treating each line's end-of-line slot
// (col == len(line)) as a stop before moving to column 0 of the next line. It
// returns ok=false when already at the last position of the buffer.
func NextPos(b LineReader, row, col int) (int, int, bool) {
	if row < 0 || row >= b.LineCount() {
		return row, col, false
	}
	if col < len(b.Line(row)) {
		return row, col + 1, true
	}
	if row < b.LineCount()-1 {
		return row + 1, 0, true
	}
	return row, col, false
}

// PrevPos retreats one buffer position, symmetric to NextPos.
func PrevPos(b LineReader, row, col int) (int, int, bool) {
	if col > 0 {
		return row, col - 1, true
	}
	if row > 0 {
		return row - 1, len(b.Line(row - 1)), true
	}
	return row, col, false
}

// clampToChar clamps a position onto a real character, mapping the end-of-line
// slot back onto the last character (or column 0 of an empty line).
func clampToChar(b LineReader, row, col int) (int, int) {
	if row < 0 {
		return 0, 0
	}
	if row >= b.LineCount() {
		row = b.LineCount() - 1
	}
	last := len(b.Line(row)) - 1
	if last < 0 {
		return row, 0
	}
	if col > last {
		col = last
	}
	if col < 0 {
		col = 0
	}
	return row, col
}

// WordForward returns the position of the start of the next word ("w").
func WordForward(b LineReader, row, col int) (int, int) {
	start := classAt(b, row, col)
	r, c, ok := NextPos(b, row, col)
	if !ok {
		return clampToChar(b, row, col)
	}
	if start != ClassSpace {
		for classAt(b, r, c) == start {
			nr, nc, ok := NextPos(b, r, c)
			if !ok {
				return clampToChar(b, r, c)
			}
			r, c = nr, nc
		}
	}
	for classAt(b, r, c) == ClassSpace {
		if len(b.Line(r)) == 0 {
			return r, 0 // empty line is itself a stop
		}
		nr, nc, ok := NextPos(b, r, c)
		if !ok {
			return clampToChar(b, r, c)
		}
		r, c = nr, nc
	}
	return r, c
}

// WordEnd returns the position of the end of the next word ("e").
func WordEnd(b LineReader, row, col int) (int, int) {
	r, c, ok := NextPos(b, row, col)
	if !ok {
		return clampToChar(b, row, col)
	}
	for classAt(b, r, c) == ClassSpace {
		nr, nc, ok := NextPos(b, r, c)
		if !ok {
			return clampToChar(b, r, c)
		}
		r, c = nr, nc
	}
	cls := classAt(b, r, c)
	for {
		nr, nc, ok := NextPos(b, r, c)
		if !ok || classAt(b, nr, nc) != cls {
			return r, c
		}
		r, c = nr, nc
	}
}

// WordBackward returns the start of the current/previous word ("b").
func WordBackward(b LineReader, row, col int) (int, int) {
	r, c, ok := PrevPos(b, row, col)
	if !ok {
		return clampToChar(b, row, col)
	}
	for classAt(b, r, c) == ClassSpace {
		if len(b.Line(r)) == 0 {
			return r, 0
		}
		pr, pc, ok := PrevPos(b, r, c)
		if !ok {
			return clampToChar(b, r, c)
		}
		r, c = pr, pc
	}
	cls := classAt(b, r, c)
	for {
		pr, pc, ok := PrevPos(b, r, c)
		if !ok || classAt(b, pr, pc) != cls {
			return clampToChar(b, r, c)
		}
		r, c = pr, pc
	}
}
