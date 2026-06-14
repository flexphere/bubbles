package textarea

import "github.com/flexphere/bubbles/internal/vim"

// firstNonBlank returns the column of the first non-whitespace rune in line, or
// 0 for a blank line. Word motions and position stepping live in the shared
// vim package (see Model.applyMotion and bracket matching, which call
// vim.WordForward / vim.NextPos on the charBuf adapter).
func firstNonBlank(line []rune) int { return vim.FirstNonBlank(line) }

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// clamp confines v to [lo, hi]. lo is kept as a parameter for a general clamp
// API even though current callers always pass 0.
//
//nolint:unparam
func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
