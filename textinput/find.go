package textinput

import (
	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// executeFind moves to / operates over the result of a character search,
// searching from fromCol (; and , nudge it so a repeated t/T advances).
func (m *Model) executeFind(c keyvind.Command, kind string, ch rune, fromCol int) {
	p := vim.FindChar(m.chars, fromCol, ch, kind, c.Count)
	if p < 0 {
		return
	}
	m.lastFindKind, m.lastFindChar = kind, ch
	if c.Operator != nil {
		m.pushUndo()
		lo, hi := findOpRange(kind, m.col, p)
		lo, hi = clamp(lo, 0, len(m.chars)-1), clamp(hi, 0, len(m.chars)-1)
		if lo <= hi {
			m.opRange(c.Operator.Name, lo, hi)
		}
		if vim.OperatorOf(c.Operator.Name) != vim.OpChange { // cfx enters insert
			m.dot = dotRecord{kind: dotFindOp, cmd: c, char: ch, findKind: kind}
		}
		return
	}
	m.col = vim.FindLanding(kind, p)
	m.clampCursor()
}

// repeatFind handles ; (same direction) and , (opposite).
func (m *Model) repeatFind(c keyvind.Command) {
	if m.lastFindKind == "" {
		return
	}
	kind := m.lastFindKind
	if c.Target.Name == cmdRepeatFindRev {
		kind = vim.ReverseFindKind(kind)
	}
	from := m.col
	switch kind {
	case vim.TillFwd:
		from = m.col + 1
	case vim.TillBack:
		from = m.col - 1
	}
	m.executeFind(c, kind, m.lastFindChar, from)
}

// findOpRange returns the inclusive [lo,hi] an operator covers for a search.
func findOpRange(kind string, col, p int) (int, int) {
	switch kind {
	case vim.FindFwd:
		return col, p
	case vim.TillFwd:
		return col, p - 1
	case vim.FindBack:
		return p, col - 1
	case vim.TillBack:
		return p + 1, col - 1
	}
	return col, col
}
