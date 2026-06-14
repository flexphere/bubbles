package vim

import "testing"

func TestTextObjectRange(t *testing.T) {
	cases := []struct {
		name   string
		line   string
		col    int
		obj    string
		lo, hi int
		wantOK bool
	}{
		{"inner word mid", "the quick fox", 5, "inner-word", 4, 8, true},   // "quick"
		{"around word", "the quick fox", 4, "around-word", 4, 9, true},     // "quick "
		{"inner dquote", `a "bc" d`, 0, "inner-dquote", 3, 4, true},        // bc
		{"around dquote", `a "bc" d`, 0, "around-dquote", 2, 5, true},      // "bc"
		{"inner paren", "f(xy) z", 0, "inner-paren", 2, 3, true},           // xy
		{"around bracket", "a[bc]d", 1, "around-bracket", 1, 4, true},      // [bc]
		{"empty quote no inner", `x "" y`, 0, "inner-dquote", 0, 0, false}, // "" has no inner
		{"no match", "abc", 0, "inner-paren", 0, 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			lo, hi, ok := TextObjectRange([]rune(c.line), c.col, c.obj)
			if ok != c.wantOK || (ok && (lo != c.lo || hi != c.hi)) {
				t.Fatalf("TextObjectRange(%q,%d,%q) = (%d,%d,%v), want (%d,%d,%v)",
					c.line, c.col, c.obj, lo, hi, ok, c.lo, c.hi, c.wantOK)
			}
		})
	}
}

func TestIsTextObject(t *testing.T) {
	if !IsTextObject("inner-word") {
		t.Error("inner-word should be a text object")
	}
	if IsTextObject("word-fwd") {
		t.Error("word-fwd is a motion, not a text object")
	}
}

func TestCaseFor(t *testing.T) {
	up, ok := CaseFor("upper")
	if !ok || up('a') != 'A' {
		t.Errorf("CaseFor(upper) wrong: ok=%v up('a')=%q", ok, up('a'))
	}
	lo, ok := CaseFor("lower")
	if !ok || lo('A') != 'a' {
		t.Errorf("CaseFor(lower) wrong")
	}
	tg, ok := CaseFor("toggle")
	if !ok || tg('a') != 'A' || tg('A') != 'a' {
		t.Errorf("CaseFor(toggle) wrong")
	}
	if _, ok := CaseFor("delete"); ok {
		t.Error("CaseFor(delete) should be false")
	}
}
