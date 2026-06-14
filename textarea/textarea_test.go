package textarea

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// feed sends each rune of s as a separate NORMAL/INSERT keystroke.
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
	m.row, m.col = 0, 0
	return m
}

func TestMotionCount(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "3l")
	if m.col != 3 {
		t.Fatalf("3l -> col %d, want 3", m.col)
	}
	m = feed(m, "w")
	if m.col != 6 {
		t.Fatalf("w -> col %d, want 6", m.col)
	}
}

func TestDeleteChar(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x")
	if m.Value() != "ello" {
		t.Fatalf("x -> %q, want %q", m.Value(), "ello")
	}
}

func TestDeleteWord(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "dw")
	if m.Value() != "world" {
		t.Fatalf("dw -> %q, want %q", m.Value(), "world")
	}
}

func TestDeleteLineDoubled(t *testing.T) {
	m := newWith("one\ntwo\nthree")
	m = feed(m, "dd")
	if m.Value() != "two\nthree" {
		t.Fatalf("dd -> %q, want %q", m.Value(), "two\nthree")
	}
}

func TestChangeWordEntersInsert(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "cw")
	if m.Mode() != ModeInsert {
		t.Fatalf("cw -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "X")
	m = key(m, tea.KeyEsc)
	if m.Value() != "X world" {
		t.Fatalf("cw X esc -> %q, want %q", m.Value(), "X world")
	}
}

func TestInsertAndEscape(t *testing.T) {
	m := newWith("ab")
	m = feed(m, "i")
	if m.Mode() != ModeInsert {
		t.Fatalf("i -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "XY")
	m = key(m, tea.KeyEsc)
	if m.Value() != "XYab" {
		t.Fatalf("i XY esc -> %q, want %q", m.Value(), "XYab")
	}
	if m.Mode() != ModeNormal {
		t.Fatalf("after esc mode %v, want NORMAL", m.Mode())
	}
}

func TestAppendOpensAfterCursor(t *testing.T) {
	m := newWith("ab")
	m = feed(m, "a") // cursor 0 -> after -> col 1
	m = feed(m, "Z")
	m = key(m, tea.KeyEsc)
	if m.Value() != "aZb" {
		t.Fatalf("aZ esc -> %q, want %q", m.Value(), "aZb")
	}
}

func TestOpenBelow(t *testing.T) {
	m := newWith("one\ntwo")
	m = feed(m, "o")
	if m.Mode() != ModeInsert {
		t.Fatalf("o -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "x")
	m = key(m, tea.KeyEsc)
	if m.Value() != "one\nx\ntwo" {
		t.Fatalf("o x esc -> %q, want %q", m.Value(), "one\nx\ntwo")
	}
}

func TestVisualDelete(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "v")
	if m.Mode() != ModeVisual {
		t.Fatalf("v -> mode %v, want VISUAL", m.Mode())
	}
	m = feed(m, "lld") // select cols 0..2 inclusive, delete
	if m.Value() != "lo" {
		t.Fatalf("v lld -> %q, want %q", m.Value(), "lo")
	}
	if m.Mode() != ModeNormal {
		t.Fatalf("after vis-delete mode %v, want NORMAL", m.Mode())
	}
}

func TestVisualLineDelete(t *testing.T) {
	m := newWith("one\ntwo\nthree")
	m = feed(m, "V")
	if m.Mode() != ModeVisualLine {
		t.Fatalf("V -> mode %v, want VISUAL LINE", m.Mode())
	}
	m = feed(m, "jd") // select line 0..1, delete
	if m.Value() != "three" {
		t.Fatalf("V jd -> %q, want %q", m.Value(), "three")
	}
}

func TestYankPaste(t *testing.T) {
	m := newWith("one\ntwo")
	m = feed(m, "yy") // yank line 0
	m = feed(m, "p")  // paste below
	if m.Value() != "one\none\ntwo" {
		t.Fatalf("yy p -> %q, want %q", m.Value(), "one\none\ntwo")
	}
}

func TestGotoTopBottom(t *testing.T) {
	m := newWith("one\ntwo\nthree")
	m = feed(m, "G")
	if m.row != 2 {
		t.Fatalf("G -> row %d, want 2", m.row)
	}
	m = feed(m, "gg")
	if m.row != 0 {
		t.Fatalf("gg -> row %d, want 0", m.row)
	}
}

func TestEscapeExitsVisual(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "v")
	m = key(m, tea.KeyEsc)
	if m.Mode() != ModeNormal {
		t.Fatalf("esc -> mode %v, want NORMAL", m.Mode())
	}
}

func TestNormalCursorClampsToLastChar(t *testing.T) {
	m := newWith("ab")
	m = feed(m, "$")
	if m.col != 1 {
		t.Fatalf("$ -> col %d, want 1 (last char in NORMAL)", m.col)
	}
}

func TestViewDoesNotPanic(t *testing.T) {
	m := newWith("one\ntwo\nthree")
	m.ShowLineNumbers = true
	for _, seq := range []string{"", "v", "ll", "V", "i"} {
		mm := feed(m, seq)
		if got := mm.View(); got == "" {
			t.Fatalf("View empty after %q", seq)
		}
	}
}

func ctrl(m Model, t tea.KeyType) Model {
	m, _ = m.Update(tea.KeyMsg{Type: t})
	return m
}

func TestUndoDeleteChar(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x") // -> "ello"
	if m.Value() != "ello" {
		t.Fatalf("x -> %q", m.Value())
	}
	m = feed(m, "u")
	if m.Value() != "hello" {
		t.Fatalf("u -> %q, want %q", m.Value(), "hello")
	}
}

func TestUndoRedo(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x")  // "ello"
	m = feed(m, "x")  // "llo"
	m = feed(m, "uu") // back to "hello"
	if m.Value() != "hello" {
		t.Fatalf("uu -> %q, want %q", m.Value(), "hello")
	}
	m = ctrl(m, tea.KeyCtrlR) // redo -> "ello"
	if m.Value() != "ello" {
		t.Fatalf("redo -> %q, want %q", m.Value(), "ello")
	}
	m = ctrl(m, tea.KeyCtrlR) // redo -> "llo"
	if m.Value() != "llo" {
		t.Fatalf("redo -> %q, want %q", m.Value(), "llo")
	}
}

func TestUndoInsertSessionIsOneUnit(t *testing.T) {
	m := newWith("ab")
	m = feed(m, "i")
	m = feed(m, "XYZ")
	m = key(m, tea.KeyEsc)
	if m.Value() != "XYZab" {
		t.Fatalf("insert -> %q", m.Value())
	}
	m = feed(m, "u") // whole insert session undone at once
	if m.Value() != "ab" {
		t.Fatalf("undo insert -> %q, want %q", m.Value(), "ab")
	}
}

func TestUndoDoesNotRecordYank(t *testing.T) {
	m := newWith("one\ntwo")
	m = feed(m, "x")  // mutate: "ne\ntwo"
	m = feed(m, "yy") // yank (no buffer change)
	m = feed(m, "u")  // should undo the x, not the yank
	if m.Value() != "one\ntwo" {
		t.Fatalf("undo after yank -> %q, want %q", m.Value(), "one\ntwo")
	}
}

func TestNewChangeClearsRedo(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x") // "ello"
	m = feed(m, "u") // "hello"
	m = feed(m, "x") // new change "ello"; redo stack cleared
	m = ctrl(m, tea.KeyCtrlR)
	if m.Value() != "ello" {
		t.Fatalf("redo after new change should be no-op, got %q", m.Value())
	}
}

func TestPasteCharwise(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "ylp") // yank 'h' (y + l motion), paste after -> "hhello"
	if m.Value() != "hhello" {
		t.Fatalf("ylp -> %q, want %q", m.Value(), "hhello")
	}
}

func TestStandaloneInsertIsInstant(t *testing.T) {
	// A lone `i` must enter INSERT immediately without waiting for a possible
	// text-object completion (iw/i"…).
	m := newWith("ab")
	m = feed(m, "i")
	if m.Mode() != ModeInsert {
		t.Fatalf("i did not enter INSERT instantly: mode=%v", m.Mode())
	}
}

func TestDeleteInnerWord(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "diw")
	if m.Value() != " world" {
		t.Fatalf("diw -> %q, want %q", m.Value(), " world")
	}
}

func TestChangeInnerWordMidWord(t *testing.T) {
	m := newWith("the quick")
	m = feed(m, "wl") // cursor mid 'quick'
	m = feed(m, "ciw")
	if m.Mode() != ModeInsert {
		t.Fatalf("ciw -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "slow")
	m = key(m, tea.KeyEsc)
	if m.Value() != "the slow" {
		t.Fatalf("ciw slow -> %q, want %q", m.Value(), "the slow")
	}
}

func TestVisualInnerWordSelectsWholeWord(t *testing.T) {
	m := newWith("the quick")
	m = feed(m, "wl")  // cursor mid 'quick'
	m = feed(m, "viw") // select whole word, not just cursor->end
	m = feed(m, "d")   // delete selection
	if m.Value() != "the " {
		t.Fatalf("viw d -> %q, want %q", m.Value(), "the ")
	}
}

func TestChangeInnerDquote(t *testing.T) {
	m := newWith(`x "hi"`)
	m = feed(m, `ci"`)
	m = feed(m, "yo")
	m = key(m, tea.KeyEsc)
	if m.Value() != `x "yo"` {
		t.Fatalf("ci\" -> %q, want %q", m.Value(), `x "yo"`)
	}
}

func TestVisualInnerDquote(t *testing.T) {
	m := newWith(`say "hi" now`)
	m = feed(m, `vi"`)
	m = feed(m, "d")
	if m.Value() != `say "" now` {
		t.Fatalf("vi\" d -> %q, want %q", m.Value(), `say "" now`)
	}
}

func TestDeleteAroundWord(t *testing.T) {
	m := newWith("the quick fox")
	m = feed(m, "w")   // cursor on 'quick'
	m = feed(m, "daw") // delete word + trailing space
	if m.Value() != "the fox" {
		t.Fatalf("daw -> %q, want %q", m.Value(), "the fox")
	}
}

func TestChangeInnerParen(t *testing.T) {
	m := newWith("f(arg)")
	m = feed(m, "ci(")
	m = feed(m, "x")
	m = key(m, tea.KeyEsc)
	if m.Value() != "f(x)" {
		t.Fatalf("ci( -> %q, want %q", m.Value(), "f(x)")
	}
}

func TestReplaceChar(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "rx") // replace 'h' with 'x'
	if m.Value() != "xello" {
		t.Fatalf("rx -> %q, want %q", m.Value(), "xello")
	}
	if m.Mode() != ModeNormal {
		t.Fatalf("after r mode %v, want NORMAL", m.Mode())
	}
}

func TestReplaceCharCount(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "3rz") // replace 3 chars
	if m.Value() != "zzzlo" {
		t.Fatalf("3rz -> %q, want %q", m.Value(), "zzzlo")
	}
}

func TestReplaceCharEscapeCancels(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "r")
	m = key(m, tea.KeyEsc) // cancel
	if m.Value() != "hello" {
		t.Fatalf("r esc -> %q, want unchanged", m.Value())
	}
}

func TestReplaceUndo(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "rx")
	m = feed(m, "u")
	if m.Value() != "hello" {
		t.Fatalf("rx u -> %q, want %q", m.Value(), "hello")
	}
}

func TestReplaceCharSpace(t *testing.T) {
	m := newWith("abc")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeySpace})
	if m.Value() != " bc" {
		t.Fatalf("r<space> -> %q, want %q", m.Value(), " bc")
	}
}

func TestVisualReplace(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "vll") // select h,e,l
	m = feed(m, "r")
	m = feed(m, "-")
	if m.Value() != "---lo" {
		t.Fatalf("vll r- -> %q, want %q", m.Value(), "---lo")
	}
}

func TestFindForward(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "fo") // to first 'o'
	if m.col != 4 {
		t.Fatalf("fo -> col %d, want 4", m.col)
	}
}

func TestTillForward(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "tw") // till 'w' -> the space before
	if m.col != 5 {
		t.Fatalf("tw -> col %d, want 5", m.col)
	}
}

func TestFindBackward(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "$")  // col 10 (last 'd')
	m = feed(m, "Fo") // back to 'o' in world (col 7)
	if m.col != 7 {
		t.Fatalf("$Fo -> col %d, want 7", m.col)
	}
}

func TestDeleteFind(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "df ") // delete through the space: "world"
	if m.Value() != "world" {
		t.Fatalf("df<space> -> %q, want %q", m.Value(), "world")
	}
}

func TestDeleteTill(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "dtw") // delete up to (not incl) 'w': "world"
	if m.Value() != "world" {
		t.Fatalf("dtw -> %q, want %q", m.Value(), "world")
	}
}

func TestChangeFind(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "cfo") // change through first 'o' -> insert
	if m.Mode() != ModeInsert {
		t.Fatalf("cfo -> mode %v, want INSERT", m.Mode())
	}
	m = feed(m, "HI")
	m = key(m, tea.KeyEsc)
	if m.Value() != "HI world" {
		t.Fatalf("cfo HI -> %q, want %q", m.Value(), "HI world")
	}
}

func TestFindNotFoundNoOp(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "fz") // no 'z'
	if m.col != 0 {
		t.Fatalf("fz -> col %d, want 0 (no-op)", m.col)
	}
}

func TestVisualFind(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "vfo") // select through first 'o' (cols 0..4)
	m = feed(m, "d")
	if m.Value() != " world" {
		t.Fatalf("vfo d -> %q, want %q", m.Value(), " world")
	}
}

func TestDotRepeatX(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "x") // "ello"
	m = feed(m, ".") // "llo"
	m = feed(m, ".") // "lo"
	if m.Value() != "lo" {
		t.Fatalf("x.. -> %q, want %q", m.Value(), "lo")
	}
}

func TestDotRepeatDeleteWord(t *testing.T) {
	m := newWith("one two three four")
	m = feed(m, "dw") // "two three four"
	m = feed(m, ".")  // "three four"
	if m.Value() != "three four" {
		t.Fatalf("dw. -> %q, want %q", m.Value(), "three four")
	}
}

func TestDotRepeatReplace(t *testing.T) {
	m := newWith("aaaa")
	m = feed(m, "rx") // "xaaa"
	m = feed(m, "l")  // move right
	m = feed(m, ".")  // replace -> "xxaa"
	if m.Value() != "xxaa" {
		t.Fatalf("rx l . -> %q, want %q", m.Value(), "xxaa")
	}
}

func TestDotRepeatInsert(t *testing.T) {
	m := newWith("xy")
	m = feed(m, "i")
	m = feed(m, "AB")
	m = key(m, tea.KeyEsc) // "ABxy", cursor on last inserted 'B' (col1)
	m = feed(m, "$")       // end -> 'y'
	m = feed(m, ".")       // repeat: insert "AB" before 'y'
	if m.Value() != "ABxABy" {
		t.Fatalf("i AB esc $ . -> %q, want %q", m.Value(), "ABxABy")
	}
}

func TestDotRepeatChangeWord(t *testing.T) {
	m := newWith("one two")
	m = feed(m, "cw")
	m = feed(m, "X")
	m = key(m, tea.KeyEsc) // "X two"
	m = feed(m, "w")       // to 'two'
	m = feed(m, ".")       // change word again -> "X X"
	if m.Value() != "X X" {
		t.Fatalf("cw X esc w . -> %q, want %q", m.Value(), "X X")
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

func TestRepeatFindSemicolon(t *testing.T) {
	m := newWith("a.b.c.d")
	m = feed(m, "f.") // col1
	m = feed(m, ";")  // col3
	if m.col != 3 {
		t.Fatalf("f. ; -> col %d, want 3", m.col)
	}
	m = feed(m, ";") // col5
	if m.col != 5 {
		t.Fatalf("f. ;; -> col %d, want 5", m.col)
	}
}

func TestRepeatFindComma(t *testing.T) {
	m := newWith("a.b.c.d")
	m = feed(m, "f.") // col1
	m = feed(m, ";")  // col3
	m = feed(m, ",")  // reverse -> back to col1
	if m.col != 1 {
		t.Fatalf("f. ; , -> col %d, want 1", m.col)
	}
}

func TestRepeatFindNoPrevNoOp(t *testing.T) {
	m := newWith("a.b.c")
	m = feed(m, ";") // nothing remembered
	if m.col != 0 {
		t.Fatalf("; with no prior find -> col %d, want 0", m.col)
	}
}

func TestRepeatFindWithOperator(t *testing.T) {
	m := newWith("a.b.c.d")
	m = feed(m, "f.") // col1
	m = feed(m, "d;") // delete from col1 through next '.' (col3): removes ".b."
	if m.Value() != "ac.d" {
		t.Fatalf("f. d; -> %q, want %q", m.Value(), "ac.d")
	}
}

func dq(m Model) Model { // press the " key
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'"'}})
	return m
}

func TestNamedRegisterYankPaste(t *testing.T) {
	m := newWith("alpha\nbeta")
	m = dq(m)
	m = feed(m, "ayy") // yank line 0 into register a
	m = feed(m, "j")   // to line 1
	m = dq(m)
	m = feed(m, "ap") // paste register a below line 1
	if m.Value() != "alpha\nbeta\nalpha" {
		t.Fatalf(`"ayy j "ap -> %q, want %q`, m.Value(), "alpha\nbeta\nalpha")
	}
}

func TestNamedRegisterIndependentFromUnnamed(t *testing.T) {
	m := newWith("AAAA\nBBBB")
	m = dq(m)
	m = feed(m, "ayy") // register a := "AAAA"
	m = feed(m, "j")
	m = feed(m, "dd") // unnamed := "BBBB"; buffer now "AAAA"
	// paste unnamed (no register prefix) -> BBBB
	m = feed(m, "p")
	if m.Value() != "AAAA\nBBBB" {
		t.Fatalf("unnamed paste -> %q, want %q", m.Value(), "AAAA\nBBBB")
	}
	// register a still holds AAAA (independent of the BBBB now in unnamed);
	// p moved the cursor to the pasted line, so "ap appends below it.
	m = dq(m)
	m = feed(m, "ap")
	if m.Value() != "AAAA\nBBBB\nAAAA" {
		t.Fatalf(`"ap -> %q, want %q`, m.Value(), "AAAA\nBBBB\nAAAA")
	}
}

func TestNamedRegisterCharwise(t *testing.T) {
	m := newWith("hello")
	m = dq(m)
	m = feed(m, "ayl") // yank 'h' into a (y + l motion)
	m = feed(m, "$")   // end
	m = dq(m)
	m = feed(m, "ap") // paste a after last char
	if m.Value() != "helloh" {
		t.Fatalf(`"ayl $ "ap -> %q, want %q`, m.Value(), "helloh")
	}
}

func TestRepeatTillAdvances(t *testing.T) {
	m := newWith("a.b.c.d") // dots at 1,3,5
	m = feed(m, "t.")       // land col0 (before first dot)
	if m.col != 0 {
		t.Fatalf("t. -> col %d, want 0", m.col)
	}
	m = feed(m, ";") // should advance to before 2nd dot (col2), not stick
	if m.col != 2 {
		t.Fatalf("t. ; -> col %d, want 2", m.col)
	}
	m = feed(m, ";") // before 3rd dot (col4)
	if m.col != 4 {
		t.Fatalf("t. ;; -> col %d, want 4", m.col)
	}
}

func search(m Model, s string) Model { // type a /…  or ?… pattern then Enter
	m = feed(m, s)
	return key(m, tea.KeyEnter)
}

func TestSearchForward(t *testing.T) {
	m := newWith("ab ab ab") // "ab" at cols 0,3,6
	m = search(m, "/ab")     // from (0,0) -> next match col3
	if m.col != 3 {
		t.Fatalf("/ab -> col %d, want 3", m.col)
	}
}

func TestSearchNextAndWrap(t *testing.T) {
	m := newWith("ab ab ab")
	m = search(m, "/ab") // col3
	m = feed(m, "n")     // col6
	if m.col != 6 {
		t.Fatalf("n -> col %d, want 6", m.col)
	}
	m = feed(m, "n") // wrap -> col0
	if m.col != 0 {
		t.Fatalf("n wrap -> col %d, want 0", m.col)
	}
}

func TestSearchPrevReverses(t *testing.T) {
	m := newWith("ab ab ab")
	m = search(m, "/ab") // col3
	m = feed(m, "N")     // reverse -> col0
	if m.col != 0 {
		t.Fatalf("N -> col %d, want 0", m.col)
	}
}

func TestSearchBackward(t *testing.T) {
	m := newWith("ab ab ab")
	m = feed(m, "$")     // col7
	m = search(m, "?ab") // backward from col7 -> col6
	if m.col != 6 {
		t.Fatalf("?ab -> col %d, want 6", m.col)
	}
}

func TestSearchMultiline(t *testing.T) {
	m := newWith("one\ntwo\nthree")
	m = search(m, "/three")
	if m.row != 2 || m.col != 0 {
		t.Fatalf("/three -> (%d,%d), want (2,0)", m.row, m.col)
	}
}

func TestSearchEscapeCancels(t *testing.T) {
	m := newWith("ab ab")
	m = feed(m, "/a")
	m = key(m, tea.KeyEsc)
	if m.col != 0 {
		t.Fatalf("/a esc -> col %d, want 0 (cancelled)", m.col)
	}
}

func TestSearchNoMatchNoOp(t *testing.T) {
	m := newWith("hello")
	m = search(m, "/zzz")
	if m.col != 0 {
		t.Fatalf("/zzz -> col %d, want 0", m.col)
	}
}

func TestSearchHighlightCols(t *testing.T) {
	m := newWith("ab ab ab")
	m = search(m, "/ab")
	hl := m.searchHighlightCols([]rune("ab ab ab"))
	for _, c := range []int{0, 1, 3, 4, 6, 7} {
		if !hl[c] {
			t.Fatalf("col %d should be highlighted", c)
		}
	}
	for _, c := range []int{2, 5} {
		if hl[c] {
			t.Fatalf("col %d (space) should not be highlighted", c)
		}
	}
}

func TestSearchHighlightOffWhenDisabled(t *testing.T) {
	m := newWith("ab ab")
	m.HlSearch = false
	m = search(m, "/ab")
	hl := m.searchHighlightCols([]rune("ab ab"))
	for c, on := range hl {
		if on {
			t.Fatalf("col %d highlighted but HlSearch is off", c)
		}
	}
}

func TestSearchHighlightIncremental(t *testing.T) {
	m := newWith("foobar foo")
	m = feed(m, "/foo") // still typing, not yet Enter
	hl := m.searchHighlightCols([]rune("foobar foo"))
	if !hl[0] || !hl[7] {
		t.Fatalf("incremental highlight missing: %v", hl)
	}
}

func TestToggleCharNormal(t *testing.T) {
	m := newWith("abc")
	m = feed(m, "~") // toggle 'a' -> 'A', cursor moves right
	if m.Value() != "Abc" || m.col != 1 {
		t.Fatalf("~ -> %q col %d, want %q col 1", m.Value(), m.col, "Abc")
	}
}

func TestToggleCharCount(t *testing.T) {
	m := newWith("abcDEF")
	m = feed(m, "3~") // toggle first 3
	if m.Value() != "ABCDEF" {
		t.Fatalf("3~ -> %q, want %q", m.Value(), "ABCDEF")
	}
}

func TestToggleCharDotRepeat(t *testing.T) {
	m := newWith("abcd")
	m = feed(m, "~") // "Abcd", col1
	m = feed(m, ".") // "ABcd", col2
	if m.Value() != "ABcd" {
		t.Fatalf("~ . -> %q, want %q", m.Value(), "ABcd")
	}
}

func TestVisualUpper(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "vee") // visual select through "hello"? select a couple words
	m = feed(m, "U")
	if m.Value()[:1] != "H" {
		t.Fatalf("visual U did not uppercase: %q", m.Value())
	}
}

func TestVisualLowerExact(t *testing.T) {
	m := newWith("HELLO")
	m = feed(m, "v")  // select 'H'
	m = feed(m, "ll") // extend to cols 0..2 "HEL"
	m = feed(m, "u")
	if m.Value() != "helLO" {
		t.Fatalf("v ll u -> %q, want %q", m.Value(), "helLO")
	}
}

func TestVisualToggle(t *testing.T) {
	m := newWith("AbCd")
	m = feed(m, "v$") // whole line
	m = feed(m, "~")
	if m.Value() != "aBcD" {
		t.Fatalf("v$ ~ -> %q, want %q", m.Value(), "aBcD")
	}
}

func TestIndentLine(t *testing.T) {
	m := newWith("foo")
	m = feed(m, ">>")
	if m.Value() != "  foo" || m.col != 2 {
		t.Fatalf(">> -> %q col %d, want %q col 2", m.Value(), m.col, "  foo")
	}
}

func TestDedentLine(t *testing.T) {
	m := newWith("    foo")
	m = feed(m, "<<") // remove one shiftwidth (2)
	if m.Value() != "  foo" {
		t.Fatalf("<< -> %q, want %q", m.Value(), "  foo")
	}
}

func TestIndentCount(t *testing.T) {
	m := newWith("a\nb\nc")
	m = feed(m, "2>>") // indent 2 lines
	if m.Value() != "  a\n  b\nc" {
		t.Fatalf("2>> -> %q, want %q", m.Value(), "  a\n  b\nc")
	}
}

func TestIndentMotion(t *testing.T) {
	m := newWith("a\nb\nc")
	m = feed(m, ">j") // current + next line
	if m.Value() != "  a\n  b\nc" {
		t.Fatalf(">j -> %q, want %q", m.Value(), "  a\n  b\nc")
	}
}

func TestVisualIndent(t *testing.T) {
	m := newWith("a\nb\nc")
	m = feed(m, "Vj") // select lines 0..1
	m = feed(m, ">")
	if m.Value() != "  a\n  b\nc" {
		t.Fatalf("Vj > -> %q, want %q", m.Value(), "  a\n  b\nc")
	}
	if m.Mode() != ModeNormal {
		t.Fatalf("after vis-indent mode %v, want NORMAL", m.Mode())
	}
}

func TestIndentEmptyLineUntouched(t *testing.T) {
	m := newWith("a\n\nb")
	m = feed(m, "3>>") // empty middle line not indented
	if m.Value() != "  a\n\n  b" {
		t.Fatalf("3>> -> %q, want %q", m.Value(), "  a\n\n  b")
	}
}

func TestIndentDotRepeat(t *testing.T) {
	m := newWith("foo")
	m = feed(m, ">>") // "  foo"
	m = feed(m, ".")  // "    foo"
	if m.Value() != "    foo" {
		t.Fatalf(">> . -> %q, want %q", m.Value(), "    foo")
	}
}

func TestJoinLines(t *testing.T) {
	m := newWith("hello\nworld")
	m = feed(m, "J")
	if m.Value() != "hello world" {
		t.Fatalf("J -> %q, want %q", m.Value(), "hello world")
	}
	if m.col != 5 { // cursor at the join column
		t.Fatalf("J -> col %d, want 5", m.col)
	}
}

func TestJoinStripsLeadingSpace(t *testing.T) {
	m := newWith("hello\n    world")
	m = feed(m, "J")
	if m.Value() != "hello world" {
		t.Fatalf("J (strip) -> %q, want %q", m.Value(), "hello world")
	}
}

func TestJoinNoSpace(t *testing.T) {
	m := newWith("foo\nbar")
	m = feed(m, "gJ")
	if m.Value() != "foobar" {
		t.Fatalf("gJ -> %q, want %q", m.Value(), "foobar")
	}
}

func TestJoinCount(t *testing.T) {
	m := newWith("a\nb\nc\nd")
	m = feed(m, "3J") // join 3 lines
	if m.Value() != "a b c\nd" {
		t.Fatalf("3J -> %q, want %q", m.Value(), "a b c\nd")
	}
}

func TestVisualJoin(t *testing.T) {
	m := newWith("a\nb\nc\nd")
	m = feed(m, "Vjj") // select lines 0..2
	m = feed(m, "J")
	if m.Value() != "a b c\nd" {
		t.Fatalf("Vjj J -> %q, want %q", m.Value(), "a b c\nd")
	}
}

func TestJoinUndo(t *testing.T) {
	m := newWith("x\ny")
	m = feed(m, "J")
	m = feed(m, "u")
	if m.Value() != "x\ny" {
		t.Fatalf("J u -> %q, want %q", m.Value(), "x\ny")
	}
}

func TestJoinDotRepeat(t *testing.T) {
	m := newWith("a\nb\nc")
	m = feed(m, "J") // "a b\nc"
	m = feed(m, ".") // "a b c"
	if m.Value() != "a b c" {
		t.Fatalf("J . -> %q, want %q", m.Value(), "a b c")
	}
}

func TestUpperInnerWord(t *testing.T) {
	m := newWith("hello world")
	m = feed(m, "gUiw") // uppercase the word under cursor
	if m.Value() != "HELLO world" {
		t.Fatalf("gUiw -> %q, want %q", m.Value(), "HELLO world")
	}
}

func TestLowerMotion(t *testing.T) {
	m := newWith("HELLO world")
	m = feed(m, "gu$") // lowercase to end of line
	if m.Value() != "hello world" {
		t.Fatalf("gu$ -> %q, want %q", m.Value(), "hello world")
	}
}

func TestToggleWordOperator(t *testing.T) {
	m := newWith("aBc dEf")
	m = feed(m, "g~w") // toggle through first word (+ space, like dw range)
	if m.Value() != "AbC dEf" {
		t.Fatalf("g~w -> %q, want %q", m.Value(), "AbC dEf")
	}
}

func TestUpperLinewiseDoubled(t *testing.T) {
	m := newWith("foo\nbar")
	m = feed(m, "gUgU") // uppercase whole line
	if m.Value() != "FOO\nbar" {
		t.Fatalf("gUgU -> %q, want %q", m.Value(), "FOO\nbar")
	}
}

func TestUpperFind(t *testing.T) {
	m := newWith("abcXdef")
	m = feed(m, "gUfX") // uppercase from cursor through 'X'
	if m.Value() != "ABCXdef" {
		t.Fatalf("gUfX -> %q, want %q", m.Value(), "ABCXdef")
	}
}

func TestUpperOperatorDotRepeat(t *testing.T) {
	m := newWith("one two")
	m = feed(m, "gUiw") // "ONE two"
	m = feed(m, "w")    // to "two"
	m = feed(m, ".")    // repeat -> "ONE TWO"
	if m.Value() != "ONE TWO" {
		t.Fatalf("gUiw w . -> %q, want %q", m.Value(), "ONE TWO")
	}
}

func TestSearchRegexDot(t *testing.T) {
	m := newWith("cat cot cut")
	m = search(m, "/c.t") // matches "cat" first (after 0,0 -> cot at col4)
	if m.col != 4 {
		t.Fatalf("/c.t -> col %d, want 4", m.col)
	}
}

func TestSearchRegexWordBoundary(t *testing.T) {
	m := newWith("foobar foo bar")
	m = search(m, `/\bfoo\b`) // only the standalone "foo" at col7
	if m.col != 7 {
		t.Fatalf(`/\bfoo\b -> col %d, want 7`, m.col)
	}
}

func TestSearchRegexAnchored(t *testing.T) {
	m := newWith("xthe\nthe end")
	m = search(m, "/^the") // start-of-line "the" -> row1 col0
	if m.row != 1 || m.col != 0 {
		t.Fatalf("/^the -> (%d,%d), want (1,0)", m.row, m.col)
	}
}

func TestSearchInvalidRegexNoOp(t *testing.T) {
	m := newWith("hello")
	m = search(m, "/[") // invalid regex -> no-op
	if m.col != 0 {
		t.Fatalf("/[ -> col %d, want 0 (no-op)", m.col)
	}
}

func TestSearchRegexHighlight(t *testing.T) {
	m := newWith("cat cot")
	m = search(m, "/c.t")
	hl := m.searchHighlightCols([]rune("cat cot"))
	for _, c := range []int{0, 1, 2, 4, 5, 6} {
		if !hl[c] {
			t.Fatalf("col %d should be highlighted by /c.t", c)
		}
	}
}

func TestMarkSetAndJumpExact(t *testing.T) {
	m := newWith("hello\nworld\nfoo")
	m = feed(m, "ll") // (0,2)
	m = feed(m, "ma") // set mark a
	m = feed(m, "G")  // jump to last line
	m = feed(m, "`a") // back to exact mark
	if m.row != 0 || m.col != 2 {
		t.Fatalf("`a -> (%d,%d), want (0,2)", m.row, m.col)
	}
}

func TestMarkJumpLine(t *testing.T) {
	m := newWith("  indented\nsecond")
	m = feed(m, "ma") // mark on line 0 at col0
	m = feed(m, "j")  // line 1
	m = feed(m, "'a") // jump to line of mark -> first non-blank
	if m.row != 0 || m.col != 2 {
		t.Fatalf("'a -> (%d,%d), want (0,2)", m.row, m.col)
	}
}

func TestMarkUnsetNoOp(t *testing.T) {
	m := newWith("abc")
	m = feed(m, "l")  // col1
	m = feed(m, "`z") // no mark z
	if m.col != 1 {
		t.Fatalf("`z -> col %d, want 1 (no-op)", m.col)
	}
}

func TestGvRestoresVisual(t *testing.T) {
	m := newWith("hello")
	m = feed(m, "vll")     // select 0..2
	m = key(m, tea.KeyEsc) // exit visual
	m = feed(m, "gv")      // restore
	if m.Mode() != ModeVisual {
		t.Fatalf("gv -> mode %v, want VISUAL", m.Mode())
	}
	m = feed(m, "d") // delete restored selection (cols 0..2)
	if m.Value() != "lo" {
		t.Fatalf("gv d -> %q, want %q", m.Value(), "lo")
	}
}

func TestStarSearchesWord(t *testing.T) {
	m := newWith("foo bar foo baz")
	m = feed(m, "*") // cursor on first "foo" -> jump to next "foo" at col8
	if m.col != 8 {
		t.Fatalf("* -> col %d, want 8", m.col)
	}
}

func TestStarWholeWordOnly(t *testing.T) {
	m := newWith("foo foobar foo")
	m = feed(m, "*") // \bfoo\b should skip "foobar", land on the last "foo" (col11)
	if m.col != 11 {
		t.Fatalf("* -> col %d, want 11", m.col)
	}
}

func TestHashSearchesBackward(t *testing.T) {
	m := newWith("foo bar foo")
	m = feed(m, "$") // end (col10, in second foo)
	m = feed(m, "#") // backward to first foo col0
	if m.col != 0 {
		t.Fatalf("# -> col %d, want 0", m.col)
	}
}

func TestMatchBracketForward(t *testing.T) {
	m := newWith("a(bcd)e")
	m = feed(m, "f(") // cursor on '('
	m = feed(m, "%")  // jump to ')'
	if m.col != 5 {
		t.Fatalf("%% -> col %d, want 5", m.col)
	}
}

func TestMatchBracketBackward(t *testing.T) {
	m := newWith("a(bcd)e")
	m = feed(m, "f)") // cursor on ')' at col5
	m = feed(m, "%")  // jump back to '(' at col1
	if m.col != 1 {
		t.Fatalf("%% backward -> col %d, want 1", m.col)
	}
}

func TestMatchBracketNested(t *testing.T) {
	m := newWith("(a(b)c)")
	m = feed(m, "%") // cursor at col0 '(' -> matching ')' at col6
	if m.col != 6 {
		t.Fatalf("%% nested -> col %d, want 6", m.col)
	}
}

func TestMatchBracketCrossLine(t *testing.T) {
	m := newWith("func() {\n  body\n}")
	m = feed(m, "f{") // cursor on '{'
	m = feed(m, "%")  // jump to '}' on line 2
	if m.row != 2 || m.col != 0 {
		t.Fatalf("%% cross-line -> (%d,%d), want (2,0)", m.row, m.col)
	}
}

func tallModel() Model {
	m := New()
	m.SetSize(40, 5) // 5 visible lines
	rows := ""
	for i := 0; i < 20; i++ {
		if i > 0 {
			rows += "\n"
		}
		rows += "line"
	}
	m.SetValue(rows)
	m.row, m.col, m.offset = 0, 0, 0
	return m
}

func TestScrollZt(t *testing.T) {
	m := tallModel()
	m = feed(m, "10j") // row 10
	m = feed(m, "zt")
	if m.offset != 10 {
		t.Fatalf("zt -> offset %d, want 10", m.offset)
	}
}

func TestScrollZz(t *testing.T) {
	m := tallModel()
	m = feed(m, "10j")
	m = feed(m, "zz") // center: 10 - 5/2 = 8
	if m.offset != 8 {
		t.Fatalf("zz -> offset %d, want 8", m.offset)
	}
}

func TestScrollZb(t *testing.T) {
	m := tallModel()
	m = feed(m, "10j")
	m = feed(m, "zb") // 10 - 5 + 1 = 6
	if m.offset != 6 {
		t.Fatalf("zb -> offset %d, want 6", m.offset)
	}
}

func TestScreenTopBottom(t *testing.T) {
	m := tallModel()
	m = feed(m, "G") // last line, offset -> 15
	m = feed(m, "H")
	if m.row != m.offset {
		t.Fatalf("H -> row %d, want offset %d", m.row, m.offset)
	}
	top := m.offset
	m = feed(m, "L")
	if m.row != top+m.visibleCount()-1 {
		t.Fatalf("L -> row %d, want %d", m.row, top+m.visibleCount()-1)
	}
}

func TestHalfPageDown(t *testing.T) {
	m := tallModel()
	m = ctrl(m, tea.KeyCtrlD) // down half (2)
	if m.row != 2 || m.offset != 2 {
		t.Fatalf("ctrl+d -> row %d offset %d, want 2/2", m.row, m.offset)
	}
}

func TestHorizontalScroll(t *testing.T) {
	m := newWith("abcdefghijklmnop") // 16 chars, one line
	m.SetSize(5, 3)                  // width 5
	m = feed(m, "$")                 // cursor to col 15
	if m.colOffset != 15-5+1 {
		t.Fatalf("$ -> colOffset %d, want %d", m.colOffset, 15-5+1)
	}
	m = feed(m, "0") // back to col 0
	if m.colOffset != 0 {
		t.Fatalf("0 -> colOffset %d, want 0", m.colOffset)
	}
}

func TestHorizontalScrollViewWindow(t *testing.T) {
	m := newWith("abcdefghij")
	m.SetSize(4, 2)
	m = feed(m, "$")
	if m.View() == "" {
		t.Fatalf("View empty")
	}
}
