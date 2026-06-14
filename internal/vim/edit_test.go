package vim

import "testing"

// fakeBuf is a minimal single-line Buffer for exercising the engine directly.
type fakeBuf struct {
	line             []rune
	row, col         int
	anchorR, anchorC int
	insert           bool
	regs             Registers
}

func (b *fakeBuf) LineCount() int                    { return 1 }
func (b *fakeBuf) Line(int) []rune                   { return b.line }
func (b *fakeBuf) Cursor() (int, int)                { return b.row, b.col }
func (b *fakeBuf) SetCursor(r, c int)                { b.row, b.col = r, c }
func (b *fakeBuf) ClampCursor()                      {}
func (b *fakeBuf) RangeText(_, sc, _, ec int) string { return string(b.line[sc : ec+1]) }
func (b *fakeBuf) DeleteRange(_, sc, _, ec int) {
	b.line = append(append([]rune{}, b.line[:sc]...), b.line[ec+1:]...)
}
func (b *fakeBuf) MapRange(_, sc, _, ec int, fn func(rune) rune) {
	for i := sc; i <= ec; i++ {
		b.line[i] = fn(b.line[i])
	}
}
func (b *fakeBuf) SetSelection(ar, ac, r, c int) { b.anchorR, b.anchorC, b.row, b.col = ar, ac, r, c }
func (b *fakeBuf) EnterInsert()                  { b.insert = true }
func (b *fakeBuf) Registers() *Registers         { return &b.regs }

func TestApplyCharOperatorDelete(t *testing.T) {
	b := &fakeBuf{line: []rune("hello")}
	ApplyCharOperator(b, "delete", 0, 0, 0, 1) // delete "he"
	if string(b.line) != "llo" {
		t.Fatalf("delete -> %q, want %q", string(b.line), "llo")
	}
	if txt, _ := b.regs.Read(); txt != "he" {
		t.Fatalf("yanked %q, want %q", txt, "he")
	}
	if b.col != 0 {
		t.Fatalf("cursor at %d, want 0", b.col)
	}
}

func TestApplyCharOperatorChangeEntersInsert(t *testing.T) {
	b := &fakeBuf{line: []rune("hello")}
	ApplyCharOperator(b, "change", 0, 0, 0, 1)
	if !b.insert {
		t.Fatal("change should enter INSERT")
	}
	if string(b.line) != "llo" {
		t.Fatalf("change -> %q, want %q", string(b.line), "llo")
	}
}

func TestApplyCharOperatorYankKeepsText(t *testing.T) {
	b := &fakeBuf{line: []rune("hello")}
	ApplyCharOperator(b, "yank", 0, 1, 0, 3) // yank "ell"
	if string(b.line) != "hello" {
		t.Fatalf("yank mutated buffer: %q", string(b.line))
	}
	if txt, _ := b.regs.Read(); txt != "ell" {
		t.Fatalf("yanked %q, want %q", txt, "ell")
	}
}

func TestApplyCharOperatorUpper(t *testing.T) {
	b := &fakeBuf{line: []rune("hello")}
	ApplyCharOperator(b, "upper", 0, 0, 0, 2) // "hel" -> "HEL"
	if string(b.line) != "HELlo" {
		t.Fatalf("upper -> %q, want %q", string(b.line), "HELlo")
	}
	if b.insert {
		t.Fatal("case operator must not enter INSERT")
	}
}

func TestOperateTextObject(t *testing.T) {
	b := &fakeBuf{line: []rune("the quick fox"), col: 5} // cursor in "quick"
	OperateTextObject(b, "delete", "inner-word")
	if string(b.line) != "the  fox" {
		t.Fatalf("diw -> %q, want %q", string(b.line), "the  fox")
	}
}

func TestSelectTextObject(t *testing.T) {
	b := &fakeBuf{line: []rune("the quick fox"), col: 5}
	SelectTextObject(b, "inner-word")
	if b.anchorC != 4 || b.col != 8 {
		t.Fatalf("viw selection = [%d,%d], want [4,8]", b.anchorC, b.col)
	}
}
