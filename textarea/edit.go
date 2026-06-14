package textarea

import (
	"strings"

	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// isLineMotion reports whether a motion makes its operator linewise (dj, dG…).
func isLineMotion(target string) bool {
	switch target {
	case cmdDown, cmdUp, cmdGotoTop, cmdGotoBottom:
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
	if m.mode.Visual() { // remember the selection for gv
		m.lastVisual = visualState{m.anchorRow, m.anchorCol, m.row, m.col, m.mode}
		m.hasLastVisual = true
	}
	m.mode = ModeNormal
	m.driver.Matcher().SetMode("normal")
	m.clampCursor()
}

func (m *Model) enterVisual(mode Mode) {
	m.mode = mode
	m.anchorRow, m.anchorCol = m.row, m.col
	m.driver.Matcher().SetMode("visual")
}

// ---- cursor / scroll --------------------------------------------------------

func (m *Model) clampCursor() {
	if len(m.lines) == 0 {
		m.lines = [][]rune{{}}
	}
	m.row = clamp(m.row, 0, len(m.lines)-1)
	maxCol := len(m.lines[m.row])
	if m.mode != ModeInsert { // a NORMAL/VISUAL cursor rests on a character
		maxCol = max(0, maxCol-1)
	}
	m.col = clamp(m.col, 0, maxCol)
}

func (m *Model) scrollToCursor() {
	if m.row < m.offset {
		m.offset = m.row
	}
	if m.row >= m.offset+m.height {
		m.offset = m.row - m.height + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
	// horizontal: keep the cursor column within the visible window
	if m.width > 0 {
		if m.col < m.colOffset {
			m.colOffset = m.col
		}
		if m.col >= m.colOffset+m.width {
			m.colOffset = m.col - m.width + 1
		}
		if m.colOffset < 0 {
			m.colOffset = 0
		}
	}
}

// ---- INSERT-mode primitives -------------------------------------------------

func (m *Model) insertRune(r rune) {
	line := m.lines[m.row]
	c := clamp(m.col, 0, len(line))
	nl := make([]rune, 0, len(line)+1)
	nl = append(nl, line[:c]...)
	nl = append(nl, r)
	nl = append(nl, line[c:]...)
	m.lines[m.row] = nl
	m.col = c + 1
	m.pref = m.col
}

func (m *Model) insertNewline() {
	line := m.lines[m.row]
	c := clamp(m.col, 0, len(line))
	head := append([]rune{}, line[:c]...)
	tail := append([]rune{}, line[c:]...)
	m.lines[m.row] = head
	m.lines = insertLine(m.lines, m.row+1, tail)
	m.row++
	m.col = 0
	m.pref = 0
}

func (m *Model) backspace() {
	if m.col > 0 {
		m.lines[m.row] = spliceOut(m.lines[m.row], m.col-1, m.col)
		m.col--
		m.pref = m.col
		return
	}
	if m.row == 0 {
		return
	}
	prev := m.lines[m.row-1]
	cur := m.lines[m.row]
	m.col = len(prev)
	m.lines[m.row-1] = append(append([]rune{}, prev...), cur...)
	m.lines = removeLine(m.lines, m.row)
	m.row--
	m.pref = m.col
}

// ---- NORMAL-mode edits ------------------------------------------------------

func (m *Model) deleteCharsOnLine(row, col, n int) {
	line := m.lines[row]
	if len(line) == 0 {
		return
	}
	hi := min(col+n, len(line))
	m.yankInto(string(line[col:hi]), false)
	m.lines[row] = spliceOut(line, col, hi)
	m.clampCursor()
}

func (m *Model) deleteToEOL() {
	line := m.lines[m.row]
	if m.col < len(line) {
		m.yankInto(string(line[m.col:]), false)
		m.lines[m.row] = append([]rune{}, line[:m.col]...)
	}
	m.clampCursor()
}

func (m *Model) openLine(idx int) {
	m.lines = insertLine(m.lines, idx, []rune{})
	m.row = clamp(idx, 0, len(m.lines)-1)
	m.col = 0
	m.pref = 0
	m.enterInsert()
}

func (m *Model) yankLines(r1, r2 int) {
	r1, r2 = clamp(r1, 0, len(m.lines)-1), clamp(r2, 0, len(m.lines)-1)
	parts := make([]string, 0, r2-r1+1)
	for i := r1; i <= r2; i++ {
		parts = append(parts, string(m.lines[i]))
	}
	m.yankInto(strings.Join(parts, "\n"), true)
}

func (m *Model) deleteLines(r1, r2 int) {
	r1, r2 = clamp(r1, 0, len(m.lines)-1), clamp(r2, 0, len(m.lines)-1)
	out := append([][]rune{}, m.lines[:r1]...)
	out = append(out, m.lines[r2+1:]...)
	if len(out) == 0 {
		out = [][]rune{{}}
	}
	m.lines = out
	m.row = clamp(r1, 0, len(m.lines)-1)
	m.col = firstNonBlank(m.lines[m.row])
	m.pref = m.col
}

func (m *Model) changeLines(r1, r2 int) {
	r1, r2 = clamp(r1, 0, len(m.lines)-1), clamp(r2, 0, len(m.lines)-1)
	out := append([][]rune{}, m.lines[:r1]...)
	out = append(out, []rune{})
	out = append(out, m.lines[r2+1:]...)
	m.lines = out
	m.row = r1
	m.col = 0
	m.pref = 0
	m.enterInsert()
}

func (m *Model) paste(after bool) {
	regText, regLinewise := m.readRegister()
	if regText == "" {
		return
	}
	if regLinewise {
		rows := strings.Split(regText, "\n")
		ins := make([][]rune, len(rows))
		for i, s := range rows {
			ins[i] = []rune(s)
		}
		idx := m.row
		if after {
			idx = m.row + 1
		}
		m.lines = insertLines(m.lines, idx, ins)
		m.row = clamp(idx, 0, len(m.lines)-1)
		m.col = firstNonBlank(m.lines[m.row])
		m.pref = m.col
		return
	}
	line := m.lines[m.row]
	at := m.col
	if after && len(line) > 0 {
		at = min(m.col+1, len(line))
	}
	head := append([]rune{}, line[:at]...)
	tail := append([]rune{}, line[at:]...)
	parts := strings.Split(regText, "\n")
	if len(parts) == 1 {
		ins := []rune(parts[0])
		nl := append(append(head, ins...), tail...)
		m.lines[m.row] = nl
		m.col = max(0, at+len(ins)-1)
		m.pref = m.col
		m.clampCursor()
		return
	}
	// Multi-line charwise register: weave it across the split line.
	first := append([]rune{}, head...)
	first = append(first, []rune(parts[0])...)
	last := append([]rune(parts[len(parts)-1]), tail...)
	mid := make([][]rune, 0, len(parts))
	for _, p := range parts[1 : len(parts)-1] {
		mid = append(mid, []rune(p))
	}
	m.lines[m.row] = first
	m.lines = insertLines(m.lines, m.row+1, append(mid, last))
	m.row += len(parts) - 1
	m.col = max(0, len(parts[len(parts)-1])-1)
	m.pref = m.col
	m.clampCursor()
}

// ---- replace (r) ------------------------------------------------------------

// doReplace applies `r`: replace the selection in VISUAL, else count characters
// from the cursor, with the character keyvind captured into Command.Arg.
func (m *Model) doReplace(r rune, count int) {
	if m.mode.Visual() {
		m.pushUndo()
		m.replaceSelection(r)
		m.toNormal()
		return
	}
	if len(m.lines[m.row]) == 0 {
		return
	}
	m.pushUndo()
	m.replaceRunAt(r, count)
	m.dot = dotRecord{kind: dotReplace, char: r, count: count}
}

// replaceRunAt overwrites count characters from the cursor with r.
func (m *Model) replaceRunAt(r rune, count int) {
	line := m.lines[m.row]
	end := min(m.col+count, len(line))
	for i := m.col; i < end; i++ {
		line[i] = r
	}
	m.col = max(m.col, end-1)
	m.clampCursor()
}

// replaceSelection overwrites every selected character with r.
func (m *Model) replaceSelection(r rune) {
	if m.mode == ModeVisualLine {
		r1, r2 := min(m.anchorRow, m.row), max(m.anchorRow, m.row)
		for rr := r1; rr <= r2; rr++ {
			fillRunes(m.lines[rr], 0, len(m.lines[rr]), r)
		}
		m.row, m.col = clamp(r1, 0, len(m.lines)-1), 0
		return
	}
	sr, sc, er, ec := m.selOrdered()
	if sr == er {
		fillRunes(m.lines[sr], sc, ec+1, r)
	} else {
		fillRunes(m.lines[sr], sc, len(m.lines[sr]), r)
		for rr := sr + 1; rr < er; rr++ {
			fillRunes(m.lines[rr], 0, len(m.lines[rr]), r)
		}
		fillRunes(m.lines[er], 0, ec+1, r)
	}
	m.row, m.col = sr, sc
}

func fillRunes(line []rune, lo, hi int, r rune) {
	lo, hi = clamp(lo, 0, len(line)), clamp(hi, 0, len(line))
	for i := lo; i < hi; i++ {
		line[i] = r
	}
}

// ---- character search (f t F T) ---------------------------------------------

// executeFind applies a character search of the given resolved kind for char ch,
// searching from fromCol (usually the cursor; ; / , nudge it past an adjacent
// match so a repeated t/T does not stick). It honors an optional operator on c
// and remembers the search for ; / ,.
func (m *Model) executeFind(c keyvind.Command, kind string, ch rune, fromCol int) {
	p := vim.FindChar(m.lines[m.row], fromCol, ch, kind, c.Count)
	if p < 0 {
		return // not found: no-op, like vim
	}
	m.lastFindKind, m.lastFindChar = kind, ch
	if c.Operator != nil {
		m.pushUndo()
		m.operateFind(c.Operator.Name, kind, p)
		if vim.OperatorOf(c.Operator.Name) != vim.OpChange { // cfx enters insert, not repeatable here
			m.dot = dotRecord{kind: dotFindOp, cmd: c, char: ch, findKind: kind}
		}
		return
	}
	m.col = vim.FindLanding(kind, p)
	m.pref = m.col
	m.clampCursor()
}

// repeatFind handles ; (same direction) and , (opposite), reusing the last
// f/t/F/T search character.
func (m *Model) repeatFind(c keyvind.Command) {
	if m.lastFindKind == "" {
		return
	}
	kind := m.lastFindKind
	if c.Target.Name == cmdRepeatFindRev {
		kind = vim.ReverseFindKind(kind)
	}
	// For a repeated t/T the cursor rests one cell from the target; nudge the
	// search origin past it so ; / , advance instead of sticking.
	from := m.col
	switch kind {
	case "till-fwd":
		from = m.col + 1
	case "till-back":
		from = m.col - 1
	}
	m.executeFind(c, kind, m.lastFindChar, from)
}

// operateFind applies an operator over the range implied by a character search.
func (m *Model) operateFind(opName, kind string, p int) {
	line := m.lines[m.row]
	var lo, hi int
	switch kind {
	case "find-fwd": // [cursor, char]
		lo, hi = m.col, p
	case "till-fwd": // [cursor, char-1]
		lo, hi = m.col, p-1
	case "find-back": // [char, cursor-1]
		lo, hi = p, m.col-1
	case "till-back": // [char+1, cursor-1]
		lo, hi = p+1, m.col-1
	}
	lo, hi = clamp(lo, 0, len(line)-1), clamp(hi, 0, len(line)-1)
	if lo > hi {
		return
	}
	m.opCharRange(opName, m.row, lo, m.row, hi)
}

// ---- VISUAL-mode edits ------------------------------------------------------

// selOrdered returns the selection corners ordered start <= end (inclusive).
func (m Model) selOrdered() (sr, sc, er, ec int) {
	ar, ac, br, bc := m.anchorRow, m.anchorCol, m.row, m.col
	if ar < br || (ar == br && ac <= bc) {
		return ar, ac, br, bc
	}
	return br, bc, ar, ac
}

func (m Model) charRangeText(sr, sc, er, ec int) string {
	if sr == er {
		line := m.lines[sr]
		lo := clamp(sc, 0, len(line))
		hi := clamp(ec+1, 0, len(line))
		return string(line[lo:hi])
	}
	var b strings.Builder
	b.WriteString(string(m.lines[sr][clamp(sc, 0, len(m.lines[sr])):]))
	b.WriteByte('\n')
	for i := sr + 1; i < er; i++ {
		b.WriteString(string(m.lines[i]))
		b.WriteByte('\n')
	}
	hi := clamp(ec+1, 0, len(m.lines[er]))
	b.WriteString(string(m.lines[er][:hi]))
	return b.String()
}

func (m *Model) deleteCharRange(sr, sc, er, ec int) {
	if sr == er {
		m.lines[sr] = spliceOut(m.lines[sr], sc, min(ec+1, len(m.lines[sr])))
		return
	}
	head := append([]rune{}, m.lines[sr][:clamp(sc, 0, len(m.lines[sr]))]...)
	tail := append([]rune{}, m.lines[er][clamp(ec+1, 0, len(m.lines[er])):]...)
	merged := append([]rune{}, head...)
	merged = append(merged, tail...)
	out := append([][]rune{}, m.lines[:sr]...)
	out = append(out, merged)
	out = append(out, m.lines[er+1:]...)
	if len(out) == 0 {
		out = [][]rune{{}}
	}
	m.lines = out
}

func (m *Model) visualOperate(op vim.Operator) {
	if m.mode == ModeVisualLine {
		r1, r2 := min(m.anchorRow, m.row), max(m.anchorRow, m.row)
		m.yankLines(r1, r2)
		switch op {
		case vim.OpYank:
			m.toNormal()
			m.row = clamp(r1, 0, len(m.lines)-1)
			m.clampCursor()
		case vim.OpDelete:
			m.deleteLines(r1, r2)
			m.toNormal()
		case vim.OpChange:
			m.changeLines(r1, r2) // stays in INSERT
		}
		return
	}

	sr, sc, er, ec := m.selOrdered()
	m.yankInto(m.charRangeText(sr, sc, er, ec), false)
	switch op {
	case vim.OpYank:
		m.toNormal()
		m.row, m.col = sr, sc
		m.clampCursor()
	case vim.OpDelete:
		m.deleteCharRange(sr, sc, er, ec)
		m.row, m.col = sr, sc
		m.toNormal()
	case vim.OpChange:
		m.deleteCharRange(sr, sc, er, ec)
		m.row, m.col = sr, sc
		m.enterInsert()
	}
}

// ---- slice helpers ----------------------------------------------------------

func spliceOut(line []rune, lo, hi int) []rune {
	lo, hi = clamp(lo, 0, len(line)), clamp(hi, 0, len(line))
	if lo >= hi {
		return line
	}
	out := make([]rune, 0, len(line)-(hi-lo))
	out = append(out, line[:lo]...)
	out = append(out, line[hi:]...)
	return out
}

func insertLine(lines [][]rune, idx int, line []rune) [][]rune {
	idx = clamp(idx, 0, len(lines))
	out := make([][]rune, 0, len(lines)+1)
	out = append(out, lines[:idx]...)
	out = append(out, line)
	out = append(out, lines[idx:]...)
	return out
}

func insertLines(lines [][]rune, idx int, ins [][]rune) [][]rune {
	idx = clamp(idx, 0, len(lines))
	out := make([][]rune, 0, len(lines)+len(ins))
	out = append(out, lines[:idx]...)
	out = append(out, ins...)
	out = append(out, lines[idx:]...)
	return out
}

func removeLine(lines [][]rune, idx int) [][]rune {
	if idx < 0 || idx >= len(lines) {
		return lines
	}
	out := append([][]rune{}, lines[:idx]...)
	out = append(out, lines[idx+1:]...)
	if len(out) == 0 {
		out = [][]rune{{}}
	}
	return out
}
