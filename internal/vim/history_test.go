package vim

import "testing"

func TestHistoryUndoRedo(t *testing.T) {
	h := NewHistory[int](0)
	h.Push(1) // undo stack: [1]
	h.Push(2) // [1,2]

	// current state is 3; undo should hand back 2 and stash 3 on redo.
	if got, ok := h.Undo(3); !ok || got != 2 {
		t.Fatalf("Undo(3) = (%d,%v), want (2,true)", got, ok)
	}
	// current is now 2; undo again -> 1, redo holds [3,2].
	if got, ok := h.Undo(2); !ok || got != 1 {
		t.Fatalf("Undo(2) = (%d,%v), want (1,true)", got, ok)
	}
	if _, ok := h.Undo(1); ok {
		t.Fatal("Undo on empty stack should report ok=false")
	}
	// redo from state 1 -> 2.
	if got, ok := h.Redo(1); !ok || got != 2 {
		t.Fatalf("Redo(1) = (%d,%v), want (2,true)", got, ok)
	}
}

func TestHistoryPushClearsRedo(t *testing.T) {
	h := NewHistory[int](0)
	h.Push(1)
	h.Undo(2) // redo: [2]
	h.Push(9) // a new change must drop the redo branch
	if _, ok := h.Redo(0); ok {
		t.Fatal("Push should have cleared the redo stack")
	}
}

func TestHistoryMaxCaps(t *testing.T) {
	h := NewHistory[int](2)
	h.Push(1)
	h.Push(2)
	h.Push(3) // 1 should be evicted
	// Undo three times: 3 then 2 then empty (1 was capped out).
	if _, ok := h.Undo(4); !ok {
		t.Fatal("expected one undo")
	}
	if _, ok := h.Undo(3); !ok {
		t.Fatal("expected two undos")
	}
	if _, ok := h.Undo(2); ok {
		t.Fatal("third undo should be empty (capped at 2)")
	}
}
