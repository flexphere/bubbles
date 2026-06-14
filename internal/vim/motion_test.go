package vim

import "testing"

// linesBuf is a read-only multi-line LineReader for motion tests.
type linesBuf [][]rune

func (b linesBuf) LineCount() int      { return len(b) }
func (b linesBuf) Line(row int) []rune { return b[row] }

func mk(rows ...string) linesBuf {
	out := make(linesBuf, len(rows))
	for i, r := range rows {
		out[i] = []rune(r)
	}
	return out
}

func TestWordForward(t *testing.T) {
	buf := mk("the quick brown")
	cases := []struct {
		col, wantR, wantC int
	}{
		{0, 0, 4},   // the -> quick
		{4, 0, 10},  // quick -> brown
		{10, 0, 14}, // brown -> clamp to last char
	}
	for _, c := range cases {
		r, col := WordForward(buf, 0, c.col)
		if r != c.wantR || col != c.wantC {
			t.Errorf("WordForward(0,%d) = (%d,%d), want (%d,%d)", c.col, r, col, c.wantR, c.wantC)
		}
	}
}

func TestWordForwardPunctuation(t *testing.T) {
	buf := mk("foo.bar baz")
	if r, c := WordForward(buf, 0, 0); r != 0 || c != 3 {
		t.Fatalf("foo-> got (%d,%d), want (0,3) on '.'", r, c)
	}
	if r, c := WordForward(buf, 0, 3); r != 0 || c != 4 {
		t.Fatalf(".-> got (%d,%d), want (0,4) on 'bar'", r, c)
	}
}

func TestWordForwardCrossLine(t *testing.T) {
	buf := mk("foo", "bar")
	if r, c := WordForward(buf, 0, 0); r != 1 || c != 0 {
		t.Fatalf("cross-line got (%d,%d), want (1,0)", r, c)
	}
}

func TestWordBackward(t *testing.T) {
	buf := mk("the quick brown")
	if r, c := WordBackward(buf, 0, 10); r != 0 || c != 4 {
		t.Fatalf("WordBackward got (%d,%d), want (0,4)", r, c)
	}
	if r, c := WordBackward(buf, 0, 6); r != 0 || c != 4 {
		t.Fatalf("WordBackward mid-word got (%d,%d), want (0,4)", r, c)
	}
}

func TestWordEnd(t *testing.T) {
	buf := mk("the quick")
	if r, c := WordEnd(buf, 0, 0); r != 0 || c != 2 {
		t.Fatalf("WordEnd got (%d,%d), want (0,2)", r, c)
	}
	if r, c := WordEnd(buf, 0, 2); r != 0 || c != 8 {
		t.Fatalf("WordEnd got (%d,%d), want (0,8)", r, c)
	}
}

func TestFirstNonBlank(t *testing.T) {
	if got := FirstNonBlank([]rune("   hi")); got != 3 {
		t.Errorf("FirstNonBlank = %d, want 3", got)
	}
	if got := FirstNonBlank([]rune("")); got != 0 {
		t.Errorf("FirstNonBlank(empty) = %d, want 0", got)
	}
}
