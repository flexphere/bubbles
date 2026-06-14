// Command form is a small showcase of the bubbles collection: a vim-like
// single-line textinput ("Name") and multi-line textarea ("Message") plus a
// Submit button. Tab cycles focus (when the focused field is in NORMAL mode, so
// Tab can still indent in INSERT); ctrl+c quits.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/keycaps"
	"github.com/flexphere/bubbles/textarea"
	"github.com/flexphere/bubbles/textinput"
)

type field int

const (
	fName field = iota
	fMessage
	fSubmit
)

type model struct {
	name      textinput.Model
	msg       textarea.Model
	keys      keycaps.Model
	focus     field
	submitted bool
}

func initialModel() model {
	name := textinput.New()
	name.SetWidth(34)
	name.Placeholder = "press i to type, esc for NORMAL"
	name.Focus()

	msg := textarea.New()
	msg.SetSize(34, 5)
	msg.ShowLineNumbers = true
	msg.Placeholder = "your message…"
	msg.Blur()

	return model{name: name, msg: msg, keys: keycaps.New(), focus: fName}
}

func (m model) Init() tea.Cmd { return nil }

// inserting reports whether the focused vim field is mid-INSERT, in which case
// Tab should reach the field instead of cycling focus.
func (m model) inserting() bool {
	switch m.focus {
	case fName:
		return m.name.Mode() == textinput.ModeInsert
	case fMessage:
		return m.msg.Mode() == textarea.ModeInsert
	default:
		return false
	}
}

func (m *model) setFocus(f field) {
	m.focus = f
	m.name.Blur()
	m.msg.Blur()
	switch f {
	case fName:
		m.name.Focus()
	case fMessage:
		m.msg.Focus()
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		if k.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.keys = m.keys.Push(k)
		if k.Type == tea.KeyTab && !m.inserting() {
			m.setFocus((m.focus + 1) % 3)
			return m, nil
		}
		if k.Type == tea.KeyShiftTab && !m.inserting() {
			m.setFocus((m.focus + 2) % 3)
			return m, nil
		}
		if m.focus == fSubmit {
			if k.Type == tea.KeyEnter || k.Type == tea.KeySpace {
				m.submitted = true
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.focus {
	case fName:
		m.name, cmd = m.name.Update(msg)
	case fMessage:
		m.msg, cmd = m.msg.Update(msg)
	}
	return m, cmd
}

func (m model) View() string {
	label := lipgloss.NewStyle().Bold(true)
	title := label.Render("bubbles — vim-like form (textinput + textarea)")

	btn := lipgloss.NewStyle().Padding(0, 2).Border(lipgloss.RoundedBorder())
	if m.focus == fSubmit {
		btn = btn.BorderForeground(lipgloss.Color("63")).
			Background(lipgloss.Color("63")).Foreground(lipgloss.Color("231")).Bold(true)
	}

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).
		Render("tab/shift+tab: move • i: insert • esc: normal • ctrl+c: quit")

	out := fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n%s\n\n%s\n\n%s\n\n%s",
		title,
		label.Render("Name"), m.name.View(),
		label.Render("Message"), m.msg.View(),
		btn.Render("Submit"),
		m.keys.View(),
		help)

	if m.submitted {
		box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("42")).Padding(0, 1).
			Render(fmt.Sprintf("submitted!\nname: %s\nmessage:\n%s", m.name.Value(), m.msg.Value()))
		out += "\n\n" + box
	}
	return out + "\n"
}

func main() {
	var opts []tea.ProgramOption
	// Opt-in full-screen mode (used when recording the README GIF) so the
	// launching shell command isn't left on screen above the UI.
	if os.Getenv("BUBBLES_ALTSCREEN") != "" {
		opts = append(opts, tea.WithAltScreen())
	}
	if _, err := tea.NewProgram(initialModel(), opts...).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
