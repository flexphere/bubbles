package vim

// Buffer is the editing surface a component exposes to the shared vim engine: a
// sequence of rune lines with a cursor, plus the few mutations an operator
// needs. A single-line input implements it with LineCount()==1; a multi-line
// editor with one entry per line. Rendering, viewport and selection display stay
// with the component — this interface is only about applying edits.
//
// All ranges are inclusive char ranges [sr,sc]..[er,ec] on the same coordinate
// system the component uses.
type Buffer interface {
	LineReader
	Cursor() (row, col int)
	SetCursor(row, col int)
	ClampCursor()
	// RangeText returns the text of the inclusive range without mutating.
	RangeText(sr, sc, er, ec int) string
	// DeleteRange removes the inclusive range from the buffer.
	DeleteRange(sr, sc, er, ec int)
	// MapRange applies fn to every rune in the inclusive range, in place.
	MapRange(sr, sc, er, ec int, fn func(rune) rune)
	// SetSelection positions the VISUAL selection anchor and cursor.
	SetSelection(anchorRow, anchorCol, row, col int)
	// EnterInsert switches the component to INSERT mode.
	EnterInsert()
	// Registers is the component's register store (yank/paste target).
	Registers() *Registers
}

// ApplyCharOperator applies a charwise operator — delete / change / yank, or a
// case conversion (upper / lower / toggle) — to the inclusive range, leaving the
// cursor at its start. This is the one place the operator semantics live, shared
// by every component.
func ApplyCharOperator(b Buffer, opName string, sr, sc, er, ec int) {
	if fn, ok := CaseFor(opName); ok { // gUiw, gu$, g~w…
		b.MapRange(sr, sc, er, ec, fn)
		b.SetCursor(sr, sc)
		b.ClampCursor()
		return
	}
	op := OperatorOf(opName)
	b.Registers().Yank(b.RangeText(sr, sc, er, ec), false)
	if op != OpYank {
		b.DeleteRange(sr, sc, er, ec)
	}
	b.SetCursor(sr, sc)
	if op == OpChange {
		b.EnterInsert()
	}
	b.ClampCursor()
}

// OperateTextObject applies a normal-mode operator to the named text object
// around the cursor (diw, ci", yi(, gUiw…), computing its range on the cursor
// line. It is a no-op when no such object surrounds the cursor.
func OperateTextObject(b Buffer, opName, objName string) {
	row, col := b.Cursor()
	s, e, ok := TextObjectRange(b.Line(row), col, objName)
	if !ok {
		return
	}
	ApplyCharOperator(b, opName, row, s, row, e)
}

// SelectTextObject sets the VISUAL selection to the named text object around the
// cursor (viw, vi"…). It is a no-op when no such object surrounds the cursor.
func SelectTextObject(b Buffer, objName string) {
	row, col := b.Cursor()
	s, e, ok := TextObjectRange(b.Line(row), col, objName)
	if !ok {
		return
	}
	b.SetSelection(row, s, row, e)
	b.ClampCursor()
}
