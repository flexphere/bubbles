package textinput

import (
	tea "github.com/charmbracelet/bubbletea"

	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

type dotKind int

const (
	dotNone dotKind = iota
	dotCommand
	dotReplace
	dotFindOp
	dotInsert
)

// dotRecord captures the last change so `.` can repeat it.
type dotRecord struct {
	kind     dotKind
	cmd      keyvind.Command
	char     rune
	findKind string
	count    int
	keys     []tea.KeyMsg
}

// recordDotForCommand opens an insert-capture session (when the command entered
// INSERT) or records a completed non-insert change.
func (m *Model) recordDotForCommand(c keyvind.Command) {
	if m.mode == ModeInsert {
		if !m.capturing {
			m.capturing = true
			m.dotKeys = nil
			if recordableInsert(c) {
				m.dotPending = dotRecord{kind: dotInsert, cmd: c}
			} else {
				m.dotPending = dotRecord{}
			}
		}
		return
	}
	if isBufferChangeCommand(c) {
		m.dot = dotRecord{kind: dotCommand, cmd: c}
	}
}

func (m *Model) finalizeInsertDot() {
	if !m.capturing {
		return
	}
	if m.dotPending.kind == dotInsert {
		m.dotPending.keys = append([]tea.KeyMsg{}, m.dotKeys...)
		m.dot = m.dotPending
	}
	m.capturing = false
	m.dotKeys = nil
	m.dotPending = dotRecord{}
}

// repeatDot replays the last recorded change at the current cursor.
func (m *Model) repeatDot() {
	d := m.dot
	switch d.kind {
	case dotCommand:
		m.apply(d.cmd)
	case dotReplace:
		if len(m.chars) == 0 {
			return
		}
		m.pushUndo()
		m.replaceRunAt(d.char, d.count)
	case dotFindOp:
		p := vim.FindChar(m.chars, m.col, d.char, d.findKind, d.cmd.Count)
		if p < 0 {
			return
		}
		m.pushUndo()
		lo, hi := findOpRange(d.findKind, m.col, p)
		lo, hi = clamp(lo, 0, len(m.chars)-1), clamp(hi, 0, len(m.chars)-1)
		if lo <= hi {
			m.opRange(d.cmd.Operator.Name, lo, hi)
		}
	case dotInsert:
		m.apply(d.cmd)
		for _, k := range d.keys {
			m.insertKey(k)
		}
		m.insertKey(tea.KeyMsg{Type: tea.KeyEsc})
	}
}

func recordableInsert(c keyvind.Command) bool {
	if c.Operator != nil {
		return vim.OperatorOf(c.Operator.Name) == vim.OpChange
	}
	switch c.Target.Name {
	case cmdInsertHere, cmdInsertAfter, cmdInsertEol, cmdInsertBol, cmdChangeEol:
		return true
	}
	return false
}

func isBufferChangeCommand(c keyvind.Command) bool {
	if c.Operator != nil {
		return vim.OperatorOf(c.Operator.Name) != vim.OpYank
	}
	switch c.Target.Name {
	case cmdDelChar, cmdDelEol, cmdToggleChar, cmdPasteAfter, cmdPasteBefore:
		return true
	}
	return false
}
