package textinput

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func feed(m Model, s string) Model {
	for _, r := range s {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

func key(m Model, t tea.KeyType) Model {
	m, _ = m.Update(tea.KeyMsg{Type: t})
	return m
}

func newWith(s string) Model {
	m := New()
	m.SetValue(s)
	m.col = 0
	return m
}

func TestMotions(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "3l")
	if m.col != 3 {
		t.Fatalf("3l -> col %d, want 3", m.col)
	}
	m = feed(m, "w")
	if m.col != 6 {
		t.Fatalf("w -> col %d, want 6", m.col)
	}
	m = feed(m, "$")
	if m.col != 10 {
		t.Fatalf("$ -> col %d, want 10", m.col)
	}
	m = feed(m, "0")
	if m.col != 0 {
		t.Fatalf("0 -> col %d, want 0", m.col)
	}
}

func TestDeleteWord(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "dw")
	if m.Value() != "world" {
		t.Fatalf("dw -> %q, want %q", m.Value(), "world")
	}
}

func TestDeleteChar(t *testing.T) {
	m := newWith("abc")
	m = feed(m, "x")
	if m.Value() != "bc" {
		t.Fatalf("x -> %q, want %q", m.Value(), "bc")
	}
}

func TestChangeWord(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "cw")
	if m.Mode() != ModeInsert {
		t.Fatalf("cw -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "X")
	m = key(m, tea.KeyEsc)
	if m.Value() != "X bar" {
		t.Fatalf("cw X esc -> %q, want %q", m.Value(), "X bar")
	}
}

func TestInsertAppend(t *testing.T) {
	m := newWith("ab")
	m = feed(m, "A")
	m = feed(m, "Z")
	m = key(m, tea.KeyEsc)
	if m.Value() != "abZ" {
		t.Fatalf("A Z esc -> %q, want %q", m.Value(), "abZ")
	}
}

func TestVisualDelete(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "vll") // select cols 0..2
	m = feed(m, "d")
	if m.Value() != "lo" {
		t.Fatalf("vll d -> %q, want %q", m.Value(), "lo")
	}
	if m.Mode() != ModeNormal {
		t.Fatalf("after vis-delete mode %v, want NORMAL", m.Mode())
	}
}

func TestYankPaste(t *testing.T) {
	m := newWith("ab")
	m = feed(m, "ylp") // yank 'a', paste after -> "aab"
	if m.Value() != "aab" {
		t.Fatalf("ylp -> %q, want %q", m.Value(), "aab")
	}
}

func TestNamedRegister(t *testing.T) {
	m := newWith("XY")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'"'}})
	m = feed(m, "ayl") // yank 'X' into register a
	m = feed(m, "x")   // delete 'X' -> "Y" (unnamed now 'X' too, but use a)
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'"'}})
	m = feed(m, "ap") // paste register a
	if m.Value() != "YX" {
		t.Fatalf(`"ayl x "ap -> %q, want %q`, m.Value(), "YX")
	}
}

func TestReplaceChar(t *testing.T) {
	m := newWith("cat")
	m = feed(m, "rb")
	if m.Value() != "bat" {
		t.Fatalf("rb -> %q, want %q", m.Value(), "bat")
	}
}

func TestToggleCase(t *testing.T) {
	m := newWith("aBc")
	m = feed(m, "3~")
	if m.Value() != "AbC" {
		t.Fatalf("3~ -> %q, want %q", m.Value(), "AbC")
	}
}

func TestUndoRedo(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x")
	m = feed(m, "u")
	if m.Value() != "hello" {
		t.Fatalf("x u -> %q, want %q", m.Value(), "hello")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	if m.Value() != "ello" {
		t.Fatalf("redo -> %q, want %q", m.Value(), "ello")
	}
}

func TestViewNoPanic(t *testing.T) {
	m := newWith("hi")
	for _, seq := range []string{"", "v", "l", "i"} {
		if feed(m, seq).View() == "" {
			t.Fatalf("View empty after %q", seq)
		}
	}
}

func TestHorizontalScroll(t *testing.T) {
	m := newWith("abcdefghij") // 10 chars
	m.SetWidth(4)
	m = feed(m, "$") // cursor to col 9
	if m.offset != 9-4+1 {
		t.Fatalf("$ -> offset %d, want %d", m.offset, 9-4+1)
	}
	m = feed(m, "0") // back to col 0
	if m.offset != 0 {
		t.Fatalf("0 -> offset %d, want 0", m.offset)
	}
}

func TestViewWindowed(t *testing.T) {
	m := newWith("abcdefghij")
	m.SetWidth(4)
	m = feed(m, "$")
	v := m.View()
	if v == "" {
		t.Fatalf("View empty")
	}
}

func TestFindForward(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "fo")
	if m.col != 4 {
		t.Fatalf("fo -> col %d, want 4", m.col)
	}
}

func TestTillAndRepeat(t *testing.T) {
	m := newWith("a.b.c.d")
	m = feed(m, "t.") // before first dot -> col0
	if m.col != 0 {
		t.Fatalf("t. -> col %d, want 0", m.col)
	}
	m = feed(m, ";") // advance to before 2nd dot -> col2
	if m.col != 2 {
		t.Fatalf("t. ; -> col %d, want 2", m.col)
	}
}

func TestFindBackwardComma(t *testing.T) {
	m := newWith("a.b.c")
	m = feed(m, "$")  // col4
	m = feed(m, "F.") // back to dot at col3
	if m.col != 3 {
		t.Fatalf("$F. -> col %d, want 3", m.col)
	}
	m = feed(m, ",") // reverse (forward) -> no further dot forward -> stays
	_ = m
}

func TestDeleteFind(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "df ") // delete through space -> "world"
	if m.Value() != "world" {
		t.Fatalf("df<space> -> %q, want %q", m.Value(), "world")
	}
}

func TestChangeTill(t *testing.T) {
	m := newWith("foo=bar")
	m = feed(m, "ct=") // change up to '=' -> insert
	if m.Mode() != ModeInsert {
		t.Fatalf("ct= -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "X")
	m = key(m, tea.KeyEsc)
	if m.Value() != "X=bar" {
		t.Fatalf("ct= X esc -> %q, want %q", m.Value(), "X=bar")
	}
}

func TestDotRepeatX(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x") // "ello"
	m = feed(m, ".") // "llo"
	if m.Value() != "llo" {
		t.Fatalf("x . -> %q, want %q", m.Value(), "llo")
	}
}

func TestDotRepeatDeleteWord(t *testing.T) {
	m := newWith("one two three")
	m = feed(m, "dw") // "two three"
	m = feed(m, ".")  // "three"
	if m.Value() != "three" {
		t.Fatalf("dw . -> %q, want %q", m.Value(), "three")
	}
}

func TestDotRepeatInsert(t *testing.T) {
	m := newWith("xy")
	m = feed(m, "i")
	m = feed(m, "AB")
	m = key(m, tea.KeyEsc) // "ABxy", cursor on 'B' col1
	m = feed(m, "$")       // to 'y'
	m = feed(m, ".")       // insert "AB" before 'y' -> "ABxABy"
	if m.Value() != "ABxABy" {
		t.Fatalf("i AB esc $ . -> %q, want %q", m.Value(), "ABxABy")
	}
}

func TestDotRepeatToggle(t *testing.T) {
	m := newWith("abcd")
	m = feed(m, "~") // "Abcd" col1
	m = feed(m, ".") // "ABcd" col2
	if m.Value() != "ABcd" {
		t.Fatalf("~ . -> %q, want %q", m.Value(), "ABcd")
	}
}

func TestDotRepeatFindDelete(t *testing.T) {
	m := newWith("a.b.c.d")
	m = feed(m, "df.") // "b.c.d"
	m = feed(m, ".")   // "c.d"
	if m.Value() != "c.d" {
		t.Fatalf("df. . -> %q, want %q", m.Value(), "c.d")
	}
}

// ---- text objects -----------------------------------------------------------

func TestChangeInnerWord(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "ciw")
	if m.Mode() != ModeInsert {
		t.Fatalf("ciw -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "X")
	m = key(m, tea.KeyEsc)
	if m.Value() != "X bar" {
		t.Fatalf("ciwX -> %q, want %q", m.Value(), "X bar")
	}
}

func TestDeleteInnerQuote(t *testing.T) {
	m := newWith(`say "hi" now`)
	m = feed(m, `di"`)
	if m.Value() != `say "" now` {
		t.Fatalf(`di" -> %q, want %q`, m.Value(), `say "" now`)
	}
}

func TestChangeInnerParen(t *testing.T) {
	m := newWith("f(x) y")
	m = feed(m, "ci(")
	m = feed(m, "Z")
	m = key(m, tea.KeyEsc)
	if m.Value() != "f(Z) y" {
		t.Fatalf("ci(Z -> %q, want %q", m.Value(), "f(Z) y")
	}
}

func TestVisualInnerWordDelete(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "viwd")
	if m.Value() != " bar" {
		t.Fatalf("viwd -> %q, want %q", m.Value(), " bar")
	}
}

// ---- case operators ---------------------------------------------------------

func TestUpperInnerWord(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "gUiw")
	if m.Value() != "FOO bar" {
		t.Fatalf("gUiw -> %q, want %q", m.Value(), "FOO bar")
	}
}

func TestLowerToEOL(t *testing.T) {
	m := newWith("FOO BAR")
	m = feed(m, "gu$")
	if m.Value() != "foo bar" {
		t.Fatalf("gu$ -> %q, want %q", m.Value(), "foo bar")
	}
}

func TestToggleWord(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "g~w")
	if m.Value() != "FOO bar" {
		t.Fatalf("g~w -> %q, want %q", m.Value(), "FOO bar")
	}
}

func TestUpperWholeField(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "gUgU")
	if m.Value() != "FOO BAR" {
		t.Fatalf("gUgU -> %q, want %q", m.Value(), "FOO BAR")
	}
}

func TestVisualUpper(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "vllU")
	if m.Value() != "FOO bar" {
		t.Fatalf("vllU -> %q, want %q", m.Value(), "FOO bar")
	}
}

func TestCaseOpDotRepeat(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "gUiw") // "FOO bar"
	m = feed(m, "w")    // cursor on "bar"
	m = feed(m, ".")    // repeat gUiw
	if m.Value() != "FOO BAR" {
		t.Fatalf("gUiw w . -> %q, want %q", m.Value(), "FOO BAR")
	}
}

// ---- visual replace ---------------------------------------------------------

func TestVisualReplace(t *testing.T) {
	m := newWith("foo bar")
	m = feed(m, "vll") // select "foo"
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if m.Value() != "xxx bar" {
		t.Fatalf("vll rx -> %q, want %q", m.Value(), "xxx bar")
	}
	if m.Mode() != ModeNormal {
		t.Fatalf("after visual r, mode %v, want NORMAL", m.Mode())
	}
}
