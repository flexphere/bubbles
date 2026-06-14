package vim

import "testing"

func TestClassOf(t *testing.T) {
	cases := []struct {
		r    rune
		want Class
	}{
		{'a', ClassWord},
		{'Z', ClassWord},
		{'7', ClassWord},
		{'_', ClassWord},
		{' ', ClassSpace},
		{'\t', ClassSpace},
		{'.', ClassPunct},
		{'(', ClassPunct},
	}
	for _, c := range cases {
		if got := ClassOf(c.r); got != c.want {
			t.Errorf("ClassOf(%q) = %d, want %d", c.r, got, c.want)
		}
	}
}

func TestRegistersUnnamed(t *testing.T) {
	var r Registers
	r.Yank("hello", true)
	text, linewise := r.Read()
	if text != "hello" || !linewise {
		t.Fatalf("unnamed Read = (%q,%v), want (hello,true)", text, linewise)
	}
}

func TestRegistersNamedAndArmConsumed(t *testing.T) {
	var r Registers
	r.Arm('a')
	r.Yank("AAA", false) // -> register a and unnamed
	r.Yank("BBB", false) // armed already consumed -> only unnamed

	r.Arm('a')
	at, _ := r.Read() // reads a, consumes arm
	if at != "AAA" {
		t.Fatalf("register a = %q, want AAA", at)
	}
	un, _ := r.Read() // no arm -> unnamed (BBB)
	if un != "BBB" {
		t.Fatalf("unnamed = %q, want BBB", un)
	}
}

func TestRegistersEmptyNamed(t *testing.T) {
	var r Registers
	r.Arm('z')
	text, _ := r.Read() // never written
	if text != "" {
		t.Fatalf("empty register z = %q, want empty", text)
	}
}
