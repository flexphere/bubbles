package textarea

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/modeline"
)

// View implements tea.Model. It renders the visible slice of the buffer inside
// the Base box, drawing the cursor and (in VISUAL / VISUAL LINE) the selection.
func (m Model) View() string {
	gutter := 0
	if m.ShowLineNumbers {
		gutter = len(strconv.Itoa(len(m.lines))) + 1
	}

	var b strings.Builder
	for vis := 0; vis < m.height; vis++ {
		r := m.offset + vis
		if m.Prompt != "" {
			b.WriteString(m.PromptStyle.Render(m.Prompt))
		}
		if m.ShowLineNumbers {
			b.WriteString(m.gutterCell(r, gutter))
		}
		if r < len(m.lines) {
			b.WriteString(m.renderLine(r))
		}
		if vis < m.height-1 {
			b.WriteByte('\n')
		}
	}

	// Base.Width counts padding, so include the padding frame to keep exactly
	// m.width text cells per line (no wrapping of long, windowed lines).
	width := m.width + gutter + lipgloss.Width(m.Prompt) + m.Base.GetHorizontalPadding()
	out := m.Base.Width(width).Render(b.String())
	switch {
	case m.searchPending:
		prompt := "/"
		if !m.searchForward {
			prompt = "?"
		}
		out += "\n" + prompt + string(m.searchInput) + lipgloss.NewStyle().Reverse(true).Render(" ")
	case m.ShowMode:
		out += "\n" + m.modeLine()
	}
	return out
}

// modeLine renders the vim-style mode indicator shown at the bottom-left,
// delegating the label and styling to the shared modeline component.
func (m Model) modeLine() string { return modeline.Render(m.mode) }

func (m Model) gutterCell(r, w int) string {
	label := "~"
	if r < len(m.lines) {
		label = strconv.Itoa(r + 1)
	}
	return m.LineNumberStyle.Render(pad(label, w))
}

// renderLine renders one buffer line with per-cell cursor / selection styling.
func (m Model) renderLine(r int) string {
	line := m.lines[r]

	// Placeholder: an empty buffer shows hint text on the first line.
	if r == 0 && len(m.lines) == 1 && len(line) == 0 && m.Placeholder != "" {
		cursor := " "
		if m.focused {
			cursor = m.CursorStyle.Render(" ")
		}
		return cursor + m.PlaceholderStyle.Render(m.Placeholder)
	}

	hl := m.searchHighlightCols(line)
	var b strings.Builder
	// Render only the horizontally-scrolled window [colOffset, colOffset+width).
	for c := m.colOffset; c < m.colOffset+m.width; c++ {
		switch {
		case c < len(line):
			b.WriteString(m.cellStyle(r, c, c < len(hl) && hl[c]).Render(string(line[c])))
		case c == len(line):
			// End-of-line slot: the cursor past EOL (INSERT / empty line) or a
			// highlighted blank so VISUAL LINE selections stay visible.
			switch {
			case m.focused && m.row == r && m.col >= len(line):
				b.WriteString(m.CursorStyle.Render(" "))
			case m.lineSelected(r):
				b.WriteString(m.SelectedStyle.Render(" "))
			}
		}
	}
	return b.String()
}

func (m Model) cellStyle(r, c int, highlighted bool) lipgloss.Style {
	if m.focused && m.row == r && m.col == c {
		return m.CursorStyle
	}
	if m.cellSelected(r, c) {
		return m.SelectedStyle
	}
	if highlighted {
		return m.SearchStyle
	}
	return m.TextStyle
}

// cellSelected reports whether (r, c) falls inside the visual selection.
func (m Model) cellSelected(r, c int) bool {
	switch m.mode {
	case ModeVisual:
		sr, sc, er, ec := m.selOrdered()
		afterStart := r > sr || (r == sr && c >= sc)
		beforeEnd := r < er || (r == er && c <= ec)
		return afterStart && beforeEnd
	case ModeVisualLine:
		return m.lineSelected(r)
	default:
		return false
	}
}

func (m Model) lineSelected(r int) bool {
	if m.mode != ModeVisualLine {
		return false
	}
	return r >= min(m.anchorRow, m.row) && r <= max(m.anchorRow, m.row)
}

// pad right-pads s with spaces to width w (left-aligned label + trailing gap).
func pad(s string, w int) string {
	if len(s) >= w {
		return s + " "
	}
	return strings.Repeat(" ", w-len(s)-1) + s + " "
}
