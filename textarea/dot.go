package textarea

import (
	tea "github.com/charmbracelet/bubbletea"

	keyvind "github.com/flexphere/keyvind"

	"github.com/flexphere/bubbles/internal/vim"
)

// dotKind tags how a recorded change is replayed by `.`.
type dotKind int

const (
	dotNone    dotKind = iota
	dotCommand         // a non-insert keyvind command (x, dd, dw, p, D…)
	dotReplace         // r<char>
	dotFindOp          // operator + character search (dfx, dty…)
	dotInsert          // an insert-producing change (i/a/o/cw…) plus its typed text
)

// dotRecord captures the last change so `.` can repeat it. Only the fields
// relevant to its kind are set.
type dotRecord struct {
	kind     dotKind
	cmd      keyvind.Command // the resolving command (dotCommand / dotFindOp / dotInsert)
	char     rune            // literal target (dotReplace / dotFindOp)
	findKind string          // resolved find kind (dotFindOp; may differ from cmd for ;/,)
	count    int             // dotReplace count
	keys     []tea.KeyMsg    // typed text for dotInsert
}

// recordDotForCommand is called after a NORMAL/VISUAL command executes. It either
// opens an insert-capture session (when the command entered INSERT) or records a
// completed non-insert change.
func (m *Model) recordDotForCommand(c keyvind.Command) {
	if m.mode == ModeInsert {
		if !m.capturing { // an insert session just started with c
			m.capturing = true
			m.dotKeys = nil
			if recordableInsert(c) {
				m.dotPending = dotRecord{kind: dotInsert, cmd: c}
			} else {
				m.dotPending = dotRecord{} // e.g. visual change: not repeatable here
			}
		}
		return
	}
	if isBufferChangeCommand(c) {
		m.dot = dotRecord{kind: dotCommand, cmd: c}
	}
}

// finalizeInsertDot commits a captured insert session (on esc) into the dot
// record, if it was a repeatable insert.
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
		if len(m.lines[m.row]) == 0 {
			return
		}
		m.pushUndo()
		m.replaceRunAt(d.char, d.count)
		m.dot = d // apply()'s recorder is not on this path; keep the record
	case dotFindOp:
		p := vim.FindChar(m.lines[m.row], m.col, d.char, d.findKind, d.cmd.Count)
		if p < 0 {
			return
		}
		m.pushUndo()
		m.operateFind(d.cmd.Operator.Name, d.findKind, p)
		m.dot = d
	case dotInsert:
		m.apply(d.cmd) // re-run the entry (deletes for cw, then enters INSERT)
		for _, k := range d.keys {
			m.insertKey(k)
		}
		m.insertKey(tea.KeyMsg{Type: tea.KeyEsc})
		m.dot = d
	}
}

// recordableInsert reports whether an insert-producing command should be
// repeatable by `.` (everything except visual-mode changes).
func recordableInsert(c keyvind.Command) bool {
	if c.Operator != nil {
		return vim.OperatorOf(c.Operator.Name) == vim.OpChange // cw, ciw, cc…
	}
	switch c.Target.Name {
	case cmdInsertHere, cmdInsertAfter, cmdInsertEol, cmdInsertBol,
		cmdOpenBelow, cmdOpenAbove, cmdChangeEol:
		return true
	}
	return false
}

// isBufferChangeCommand reports whether a non-insert command modified the buffer
// (and is therefore a `.`-repeatable change). Visual edits are intentionally
// excluded.
func isBufferChangeCommand(c keyvind.Command) bool {
	if c.Operator != nil {
		return vim.OperatorOf(c.Operator.Name) != vim.OpYank
	}
	switch c.Target.Name {
	case cmdDelChar, cmdDelEol, cmdToggleChar, cmdJoin, cmdJoinNospace,
		cmdPasteAfter, cmdPasteBefore:
		return true
	}
	return false
}
