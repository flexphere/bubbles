// Command caps showcases the keycaps overlay on its own: type anything — even
// esc, tab, ctrl+r or space — and watch the recently pressed keys appear as
// captioned caps. ctrl+c quits.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/keycaps"
)

type model struct{ keys keycaps.Model }

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		if k.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.keys = m.keys.Push(k)
	}
	return m, nil
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).
		Render("bubbles/keycaps — keystroke overlay")
	hint := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).
		Render("type anything — even esc, tab, ctrl+r, space — to see it captioned")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render("ctrl+c: quit")

	return fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s\n", title, hint, m.keys.View(), help)
}

func main() {
	var opts []tea.ProgramOption
	// Opt-in full-screen mode (used when recording the README GIF) so the
	// launching shell command isn't left on screen above the UI.
	if os.Getenv("BUBBLES_ALTSCREEN") != "" {
		opts = append(opts, tea.WithAltScreen())
	}
	if _, err := tea.NewProgram(model{keys: keycaps.New()}, opts...).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
