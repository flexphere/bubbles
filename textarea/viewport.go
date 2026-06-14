package textarea

// visibleCount is how many real buffer lines are shown from the current offset.
func (m Model) visibleCount() int {
	return min(m.height, len(m.lines)-m.offset)
}

// centerView / scrollTop / scrollBottom implement zz / zt / zb: reposition the
// viewport so the cursor line sits in the middle / top / bottom.
func (m *Model) centerView()   { m.offset = max(0, m.row-m.height/2) }
func (m *Model) scrollTop()    { m.offset = max(0, m.row) }
func (m *Model) scrollBottom() { m.offset = max(0, m.row-m.height+1) }

// screenTop / screenMid / screenBottom implement H / M / L: move the cursor to
// the top / middle / bottom visible line.
func (m *Model) screenTop() {
	m.row = clamp(m.offset, 0, len(m.lines)-1)
	m.col = firstNonBlank(m.lines[m.row])
	m.pref = m.col
}

func (m *Model) screenMid() {
	m.row = clamp(m.offset+m.visibleCount()/2, 0, len(m.lines)-1)
	m.col = firstNonBlank(m.lines[m.row])
	m.pref = m.col
}

func (m *Model) screenBottom() {
	m.row = clamp(m.offset+m.visibleCount()-1, 0, len(m.lines)-1)
	m.col = firstNonBlank(m.lines[m.row])
	m.pref = m.col
}

// halfPage implements ctrl+d / ctrl+u: move the cursor and viewport by half a
// screen (dir = +1 down, -1 up).
func (m *Model) halfPage(dir int) {
	step := max(1, m.height/2) * dir
	m.row = clamp(m.row+step, 0, len(m.lines)-1)
	m.offset = clamp(m.offset+step, 0, max(0, len(m.lines)-1))
	m.col = min(m.pref, max(0, len(m.lines[m.row])-1))
}
