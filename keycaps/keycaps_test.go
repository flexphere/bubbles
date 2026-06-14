package keycaps

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func rune1(r rune) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}} }

func TestLabel(t *testing.T) {
	cases := []struct {
		name string
		msg  tea.KeyMsg
		want string
	}{
		{"rune", rune1('a'), "a"},
		{"space", tea.KeyMsg{Type: tea.KeySpace}, "space"},
		{"enter", tea.KeyMsg{Type: tea.KeyEnter}, "enter"},
		{"esc", tea.KeyMsg{Type: tea.KeyEsc}, "esc"},
		{"tab", tea.KeyMsg{Type: tea.KeyTab}, "tab"},
		{"shift+tab", tea.KeyMsg{Type: tea.KeyShiftTab}, "shift+tab"},
		{"backspace", tea.KeyMsg{Type: tea.KeyBackspace}, "bksp"},
		{"ctrl+r", tea.KeyMsg{Type: tea.KeyCtrlR}, "ctrl+r"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Label(c.msg); got != c.want {
				t.Fatalf("Label(%s) = %q, want %q", c.name, got, c.want)
			}
		})
	}
}

func TestPushWindowsToMax(t *testing.T) {
	m := New()
	m.Max = 3
	for _, r := range "abcde" {
		m = m.Push(rune1(r))
	}
	got := strings.Join(m.Keys(), "")
	if got != "cde" {
		t.Fatalf("after pushing abcde with Max=3, Keys() = %q, want %q", got, "cde")
	}
}

func TestPushIsImmutable(t *testing.T) {
	a := New().Push(rune1('x'))
	b := a.Push(rune1('y'))
	if got := strings.Join(a.Keys(), ""); got != "x" {
		t.Fatalf("original model mutated by later Push: Keys() = %q, want %q", got, "x")
	}
	if got := strings.Join(b.Keys(), ""); got != "xy" {
		t.Fatalf("derived model Keys() = %q, want %q", got, "xy")
	}
}

func TestZeroMaxFallsBackToDefault(t *testing.T) {
	var m Model // zero value, Max == 0
	for i := 0; i < DefaultMax+5; i++ {
		m = m.Push(rune1('a'))
	}
	if len(m.Keys()) != DefaultMax {
		t.Fatalf("zero-value Max kept %d keys, want DefaultMax=%d", len(m.Keys()), DefaultMax)
	}
}

func TestViewLabelOnlyWhenEmpty(t *testing.T) {
	m := New()
	if !strings.Contains(m.View(), "keys") {
		t.Fatalf("empty View should still show the label, got %q", m.View())
	}
	m = m.Push(rune1('z'))
	if !strings.Contains(m.View(), "z") {
		t.Fatalf("View after pushing 'z' should contain it, got %q", m.View())
	}
}

func TestViewNoLabelWhenLabelEmpty(t *testing.T) {
	m := New()
	m.Label = ""
	if got := m.View(); got != "" {
		t.Fatalf("empty model with no label should render nothing, got %q", got)
	}
}
