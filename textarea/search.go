package textarea

import (
	"regexp"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/flexphere/bubbles/internal/vim"
)

// pos is a buffer position used by the plain-substring search.
type pos struct{ row, col int }

// applySearchKey handles a keystroke while the `/` or `?` pattern prompt is open.
// Printable keys extend the pattern; enter runs the search; esc cancels;
// backspace deletes (and cancels on an empty pattern).
func (m *Model) applySearchKey(k tea.KeyMsg) {
	switch k.Type {
	case tea.KeyEsc:
		m.searchPending = false
		m.searchInput = nil
	case tea.KeyEnter:
		m.searchPending = false
		if len(m.searchInput) > 0 {
			m.lastSearch = string(m.searchInput)
			m.lastSearchForward = m.searchForward
			m.runSearch(m.lastSearch, m.searchForward)
		}
		m.searchInput = nil
	case tea.KeyBackspace:
		if len(m.searchInput) == 0 {
			m.searchPending = false
			return
		}
		m.searchInput = m.searchInput[:len(m.searchInput)-1]
	case tea.KeySpace:
		m.searchInput = append(m.searchInput, ' ')
	case tea.KeyRunes:
		m.searchInput = append(m.searchInput, k.Runes...)
	}
}

// searchNext / searchPrev repeat the last search (n / N). searchPrev flips the
// stored direction.
func (m *Model) searchNext() {
	if m.lastSearch != "" {
		m.runSearch(m.lastSearch, m.lastSearchForward)
	}
}

func (m *Model) searchPrev() {
	if m.lastSearch != "" {
		m.runSearch(m.lastSearch, !m.lastSearchForward)
	}
}

// searchWord implements * and #: search for the whole word under (or next on
// the line after) the cursor.
func (m *Model) searchWord(forward bool) {
	line := m.lines[m.row]
	c := m.col
	for c < len(line) && vim.ClassOf(line[c]) != vim.ClassWord {
		c++
	}
	if c >= len(line) {
		return
	}
	s, e, _ := vim.TextObjectRange(line, c, "inner-word")
	pattern := `\b` + regexp.QuoteMeta(string(line[s:e+1])) + `\b`
	m.lastSearch = pattern
	m.lastSearchForward = forward
	// Start past the current word so the search lands on a *different*
	// occurrence (forward from its end, backward from its start).
	if forward {
		m.col = e
	} else {
		m.col = s
	}
	m.runSearch(pattern, forward)
}

// runSearch moves the cursor to the next match of pattern in the given
// direction, wrapping around the buffer. It is a no-op when there is no match.
func (m *Model) runSearch(pattern string, forward bool) {
	matches := m.allMatches(pattern)
	if len(matches) == 0 {
		return
	}
	cur := pos{m.row, m.col}
	var target pos
	if forward {
		target = matches[0] // wrap target = first match
		for _, p := range matches {
			if p.row > cur.row || (p.row == cur.row && p.col > cur.col) {
				target = p
				break
			}
		}
	} else {
		target = matches[len(matches)-1] // wrap target = last match
		for i := len(matches) - 1; i >= 0; i-- {
			p := matches[i]
			if p.row < cur.row || (p.row == cur.row && p.col < cur.col) {
				target = p
				break
			}
		}
	}
	m.row, m.col = target.row, target.col
	m.pref = m.col
	m.clampCursor()
}

// allMatches returns the start position of every (non-empty) match of the
// pattern in the buffer, in row-major order. The pattern is a Go RE2 regular
// expression; an invalid pattern yields no matches.
func (m Model) allMatches(pattern string) []pos {
	re := compilePattern(pattern)
	if re == nil {
		return nil
	}
	var out []pos
	for r, line := range m.lines {
		s := string(line)
		for _, loc := range re.FindAllStringIndex(s, -1) {
			if loc[1] == loc[0] {
				continue // skip zero-width matches
			}
			out = append(out, pos{r, utf8.RuneCountInString(s[:loc[0]])})
		}
	}
	return out
}

func compilePattern(pattern string) *regexp.Regexp {
	if pattern == "" {
		return nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	return re
}

// activePattern is the pattern to highlight: the in-progress input while typing,
// otherwise the last completed search.
func (m Model) activePattern() string {
	if m.searchPending {
		return string(m.searchInput)
	}
	return m.lastSearch
}

// searchHighlightCols returns, for line, a per-column flag marking the cells
// covered by a match of the active pattern (empty when highlighting is off).
func (m Model) searchHighlightCols(line []rune) []bool {
	cols := make([]bool, len(line))
	if !m.HlSearch {
		return cols
	}
	re := compilePattern(m.activePattern())
	if re == nil {
		return cols
	}
	s := string(line)
	for _, loc := range re.FindAllStringIndex(s, -1) {
		if loc[1] == loc[0] {
			continue
		}
		lo := utf8.RuneCountInString(s[:loc[0]])
		hi := utf8.RuneCountInString(s[:loc[1]])
		for i := lo; i < hi && i < len(cols); i++ {
			cols[i] = true
		}
	}
	return cols
}
