// Command demo is an interactive showcase of the vimtextarea component: a
// modal, vim-like text area plus a Submit button. Tab moves focus between the
// editor and the button; ctrl+c quits.
//
// In the editor:
//
//	NORMAL  h l j k 0 $ ^ w b e gg G  move
//	        f<c> t<c> F<c> T<c>  ; ,    character search + repeat (dfx, ctx…)
//	        /re<CR> ?re<CR> n N         regex search (RE2) + repeat
//	        m{x} `{x} '{x}  gv          marks / restore last selection
//	        *  #  %                     search word under cursor / match bracket
//	        zz zt zb  H M L  C-d C-u    viewport: recenter / screen pos / half-page
//	        .                           repeat last change
//	        i a A I o O                enter INSERT
//	        v V                        enter VISUAL / VISUAL LINE
//	        x r<c> D  dd dw d$ cc cw  yy yw  p P   edit
//	        u ctrl+r                    undo / redo
//	        "<a-z> + y/d/p               named registers ("ayy, "ap)
//	        ~  gU gu g~ {motion}         toggle / upper / lower case (gUiw, gu$)
//	        (visual u U ~)               case-change selection
//	        >> <<  >j  (visual > <)      indent / dedent
//	        J gJ  (visual J)             join lines
//	        diw ciw daw  di" ci"  ci(   text objects (operator + i/a + obj)
//	INSERT  type text; esc -> NORMAL
//	VISUAL  motions extend selection; d y c act on it; esc -> NORMAL
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/keycaps"
	"github.com/flexphere/bubbles/textarea"
)

type focus int

const (
	focusEditor focus = iota
	focusButton
)

type model struct {
	ta        textarea.Model
	keys      keycaps.Model
	focus     focus
	submitted string
}

func initialModel() model {
	ta := textarea.New()
	ta.SetSize(50, 8)
	ta.ShowLineNumbers = true
	ta.Prompt = ""
	ta.Placeholder = "Type here. Press 'i' to insert, esc for NORMAL."
	ta.SetValue("the quick brown fox\njumps over\nthe lazy dog")
	ta.Focus()
	return model{ta: ta, keys: keycaps.New()}
}

func (m model) Init() tea.Cmd { return m.ta.Init() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		if k.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.keys = m.keys.Push(k)
		// Tab cycles focus, but only when the editor is not mid-insert (so Tab
		// can still indent inside the text).
		if k.Type == tea.KeyTab && (m.focus != focusEditor || m.ta.Mode() != textarea.ModeInsert) {
			if m.focus == focusEditor {
				m.focus = focusButton
				m.ta.Blur()
			} else {
				m.focus = focusEditor
				m.ta.Focus()
			}
			return m, nil
		}
		if m.focus == focusButton {
			switch k.Type {
			case tea.KeyEnter, tea.KeySpace:
				m.submitted = m.ta.Value()
				return m, nil
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.ta, cmd = m.ta.Update(msg)
	return m, cmd
}

func (m model) View() string {
	title := lipgloss.NewStyle().Bold(true).Render("bubbles/textarea — vim-like textarea (keyvind)")

	button := "  Submit  "
	btnStyle := lipgloss.NewStyle().Padding(0, 1).Border(lipgloss.RoundedBorder())
	if m.focus == focusButton {
		btnStyle = btnStyle.
			BorderForeground(lipgloss.Color("63")).
			Background(lipgloss.Color("63")).
			Foreground(lipgloss.Color("231")).
			Bold(true)
	}

	help := lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(
		"tab: focus editor/button • ctrl+c: quit")

	// The mode indicator is rendered by the component at its bottom-left; the
	// keys row echoes recent keystrokes just under the editor.
	out := fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n\n%s",
		title, m.ta.View(), m.keys.View(), btnStyle.Render(button), help)

	if m.submitted != "" {
		box := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("42")).
			Padding(0, 1).
			Render("submitted:\n" + m.submitted)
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
