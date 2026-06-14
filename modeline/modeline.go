// Package modeline renders a vim-style mode indicator ("-- INSERT --") for the
// collection's modal components. The bold, colour-per-mode label that textarea
// draws at its bottom-left lives here, so any host — or the textinput example —
// can show the same indicator from a component's Mode().
package modeline

import (
	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/internal/vim"
)

// Mode is re-exported so callers can name modes without importing internal/vim.
// In practice you pass a component's Mode() straight in.
type Mode = vim.Mode

// The editing modes (re-exported from the shared vim package).
const (
	ModeNormal     = vim.ModeNormal
	ModeInsert     = vim.ModeInsert
	ModeVisual     = vim.ModeVisual
	ModeVisualLine = vim.ModeVisualLine
)

// defaultStyles is the package default: bold, blue NORMAL, green INSERT, magenta
// VISUAL / VISUAL LINE.
var defaultStyles = map[vim.Mode]lipgloss.Style{
	vim.ModeNormal:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63")),
	vim.ModeInsert:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42")),
	vim.ModeVisual:     lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213")),
	vim.ModeVisualLine: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213")),
}

// Model renders a mode label. The zero value works (it falls back to the default
// styling); New makes the per-mode styles explicit so they can be themed.
type Model struct {
	// Styles maps a mode to the lipgloss style for its label. Missing entries
	// fall back to the package default.
	Styles map[vim.Mode]lipgloss.Style
}

// New returns a Model with a copy of the default per-mode styles, ready to theme.
func New() Model {
	s := make(map[vim.Mode]lipgloss.Style, len(defaultStyles))
	for k, v := range defaultStyles {
		s[k] = v
	}
	return Model{Styles: s}
}

// Render returns the styled indicator for mode, e.g. "-- INSERT --".
func (m Model) Render(mode vim.Mode) string {
	style, ok := m.Styles[mode]
	if !ok {
		style = defaultStyles[mode]
	}
	return style.Render("-- " + mode.String() + " --")
}

// Render returns the default-styled indicator for mode. It is the stateless
// shortcut used by components that don't need custom theming.
func Render(mode vim.Mode) string { return Model{}.Render(mode) }
