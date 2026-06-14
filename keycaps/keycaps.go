// Package keycaps is a tiny bubbletea component that echoes recently pressed
// keys as a row of little caps — handy for screencasts, demos, and teaching, so
// viewers can see which keys drive what they're watching.
//
// It is a passive display: feed it every key your program sees and render it
// wherever you like.
//
//	caps := keycaps.New()
//	// in Update, for each tea.KeyMsg k:
//	caps = caps.Push(k)
//	// in View:
//	s := caps.View() // "keys  c  i  w  …"
//
// The model is a value type (bubbletea convention): Push returns an updated
// copy rather than mutating in place.
package keycaps

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// DefaultMax is the number of recent keys shown when Max is left at zero.
const DefaultMax = 14

// Model remembers the last few keystrokes and renders them as caps. The Label,
// LabelStyle, CapStyle and Max fields are exported so callers can theme the row;
// the zero value is usable but New applies sensible defaults.
type Model struct {
	// Max is the most recent keys to keep; <= 0 means DefaultMax.
	Max int
	// Label is the prefix shown before the caps (e.g. "keys"); empty hides it.
	Label string
	// LabelStyle styles the Label, CapStyle styles each key cap.
	LabelStyle lipgloss.Style
	CapStyle   lipgloss.Style

	keys []string
}

// New returns a Model with the default window size, label and styling.
func New() Model {
	return Model{
		Max:        DefaultMax,
		Label:      "keys",
		LabelStyle: lipgloss.NewStyle().Foreground(lipgloss.Color("241")),
		CapStyle: lipgloss.NewStyle().
			Padding(0, 1).
			MarginRight(1).
			Background(lipgloss.Color("237")).
			Foreground(lipgloss.Color("231")),
	}
}

// max returns the effective window size.
func (m Model) max() int {
	if m.Max > 0 {
		return m.Max
	}
	return DefaultMax
}

// Push records a key press and returns the updated model, dropping the oldest
// key once the window is full. The receiver is not mutated.
func (m Model) Push(k tea.KeyMsg) Model {
	ks := make([]string, len(m.keys), len(m.keys)+1)
	copy(ks, m.keys)
	ks = append(ks, Label(k))
	if n := m.max(); len(ks) > n {
		ks = ks[len(ks)-n:]
	}
	m.keys = ks
	return m
}

// Clear forgets the remembered keys, returning the updated model.
func (m Model) Clear() Model {
	m.keys = nil
	return m
}

// Keys returns the current key labels, oldest first.
func (m Model) Keys() []string {
	return append([]string(nil), m.keys...)
}

// View renders the Label followed by the remembered keys as caps. When the
// Label is non-empty it is always shown, so the surrounding layout keeps a
// fixed height even before any key is pressed.
func (m Model) View() string {
	row := ""
	if m.Label != "" {
		row = m.LabelStyle.Render(m.Label)
	}
	if len(m.keys) == 0 {
		return row
	}
	caps := make([]string, 0, len(m.keys)+1)
	if row != "" {
		caps = append(caps, row+" ")
	}
	for _, k := range m.keys {
		caps = append(caps, m.CapStyle.Render(k))
	}
	return lipgloss.JoinHorizontal(lipgloss.Left, caps...)
}

// Label returns a compact, human-readable name for a key press
// (e.g. "a", "esc", "ctrl+r", "space").
func Label(k tea.KeyMsg) string {
	switch k.Type {
	case tea.KeyRunes:
		return k.String()
	case tea.KeySpace:
		return "space"
	case tea.KeyEnter:
		return "enter"
	case tea.KeyEsc:
		return "esc"
	case tea.KeyTab:
		return "tab"
	case tea.KeyShiftTab:
		return "shift+tab"
	case tea.KeyBackspace:
		return "bksp"
	default:
		return k.String() // ctrl+r, ctrl+d, …
	}
}
