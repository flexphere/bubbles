package textarea

import "testing"

func TestFirstNonBlank(t *testing.T) {
	if got := firstNonBlank([]rune("   hi")); got != 3 {
		t.Errorf("firstNonBlank = %d, want 3", got)
	}
	if got := firstNonBlank([]rune("")); got != 0 {
		t.Errorf("firstNonBlank(empty) = %d, want 0", got)
	}
}

func TestSpliceOut(t *testing.T) {
	got := string(spliceOut([]rune("hello"), 1, 3))
	if got != "hlo" {
		t.Errorf("spliceOut = %q, want %q", got, "hlo")
	}
}
