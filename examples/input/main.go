// Command input showcases the vim-like textinput component (single-line) with a
// keycaps overlay below it. Press i to insert, esc for NORMAL; ctrl+c quits.
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/keycaps"
	"github.com/flexphere/bubbles/modeline"
	"github.com/flexphere/bubbles/textinput"
)

type model struct {
	ti   textinput.Model
	keys keycaps.Model
}

func initialModel() model {
	ti := textinput.New()
	ti.SetWidth(40)
	ti.Placeholder = "press i to insert, esc for NORMAL"
	ti.SetValue("the quick brown fox")
	ti.Focus()
	return model{ti: ti, keys: keycaps.New()}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		if k.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.keys = m.keys.Push(k)
	}

	var cmd tea.Cmd
	m.ti, cmd = m.ti.Update(msg)
	return m, cmd
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).
		Render("bubbles/textinput — vim-like single-line input (keyvind)")
	help := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).
		Render("i: insert • esc: normal • ctrl+c: quit")

	return fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n\n%s\n",
		title,
		m.ti.View(),
		modeline.Render(m.ti.Mode()),
		m.keys.View(),
		help)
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
