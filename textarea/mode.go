// Package textarea is a multi-line text input for bubbletea with vim-like modal
// editing. It owns its own buffer and rendering (rather than wrapping
// charmbracelet's bubbles/textarea) so that VISUAL / VISUAL LINE selections can
// be highlighted directly, and delegates the vim grammar (motions, operators,
// counts, mode switches) to the keyvind matcher via the teakit adapter.
//
// The division of labor mirrors keyvind's design: keyvind is the parser that
// resolves a key sequence such as "3dw" into a structured Command; this package
// is the editor that applies the resolved command to the buffer.
package textarea

import "github.com/flexphere/bubbles/internal/vim"

// Mode is the active editing mode, mirroring vim's modes. It aliases the shared
// vim.Mode so a single modeline can render any component's mode.
type Mode = vim.Mode

// The editing modes (re-exported from the shared vim package).
const (
	ModeNormal     = vim.ModeNormal
	ModeInsert     = vim.ModeInsert
	ModeVisual     = vim.ModeVisual
	ModeVisualLine = vim.ModeVisualLine
)
