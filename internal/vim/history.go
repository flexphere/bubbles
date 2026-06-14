package vim

// History is a generic undo/redo stack. The component owns the snapshot type S
// (how it captures and restores its buffer); History only manages the two stacks
// and the vim-like swap between them. A max of 0 means unbounded.
type History[S any] struct {
	undo, redo []S
	max        int
}

// NewHistory returns a History that keeps at most max undo points (0 = unbounded).
func NewHistory[S any](max int) History[S] { return History[S]{max: max} }

// Push records cur as a new undo point and clears the redo stack. Call it once
// at the start of a change (vim-like granularity).
func (h *History[S]) Push(cur S) {
	h.undo = append(h.undo, cur)
	if h.max > 0 && len(h.undo) > h.max {
		h.undo = h.undo[len(h.undo)-h.max:]
	}
	h.redo = nil
}

// Undo pops the most recent undo snapshot and returns it, pushing cur onto the
// redo stack. ok is false when there is nothing to undo.
func (h *History[S]) Undo(cur S) (snapshot S, ok bool) {
	if len(h.undo) == 0 {
		return snapshot, false
	}
	snapshot = h.undo[len(h.undo)-1]
	h.undo = h.undo[:len(h.undo)-1]
	h.redo = append(h.redo, cur)
	return snapshot, true
}

// Redo pops the most recent redo snapshot and returns it, pushing cur back onto
// the undo stack. ok is false when there is nothing to redo.
func (h *History[S]) Redo(cur S) (snapshot S, ok bool) {
	if len(h.redo) == 0 {
		return snapshot, false
	}
	snapshot = h.redo[len(h.redo)-1]
	h.redo = h.redo[:len(h.redo)-1]
	h.undo = append(h.undo, cur)
	return snapshot, true
}
