package vim

// TextObjectSpec maps a vim text-object key sequence to a handler name. Several
// key sequences can resolve to the same object (e.g. i( i) ib all mean "inner
// paren").
type TextObjectSpec struct {
	Keys string
	Name string
}

// TextObjects is the supported set, shared by the input components. Ranges are
// computed on a single line, so quote/bracket objects are matched within one
// line (sufficient for a single-line input and the textarea's cursor line).
var TextObjects = []TextObjectSpec{
	{"iw", "inner-word"}, {"aw", "around-word"},
	{`i"`, "inner-dquote"}, {`a"`, "around-dquote"},
	{"i'", "inner-squote"}, {"a'", "around-squote"},
	{"i`", "inner-btick"}, {"a`", "around-btick"},
	{"i(", "inner-paren"}, {"i)", "inner-paren"}, {"ib", "inner-paren"},
	{"a(", "around-paren"}, {"a)", "around-paren"}, {"ab", "around-paren"},
	{"i{", "inner-brace"}, {"i}", "inner-brace"}, {"iB", "inner-brace"},
	{"a{", "around-brace"}, {"a}", "around-brace"}, {"aB", "around-brace"},
	{"i[", "inner-bracket"}, {"i]", "inner-bracket"},
	{"a[", "around-bracket"}, {"a]", "around-bracket"},
	// "<" is keyvind's bracket-token start, so a literal "<" is written "<lt>".
	{"i<lt>", "inner-angle"}, {"i>", "inner-angle"},
	{"a<lt>", "around-angle"}, {"a>", "around-angle"},
}

var textObjectNames = func() map[string]bool {
	s := make(map[string]bool, len(TextObjects))
	for _, t := range TextObjects {
		s[t.Name] = true
	}
	return s
}()

// IsTextObject reports whether name is a text-object handler name.
func IsTextObject(name string) bool { return textObjectNames[name] }

// TextObjectRange returns the inclusive [start,end] columns of the named text
// object on line, relative to the cursor at col. ok is false when no such object
// surrounds the cursor.
func TextObjectRange(line []rune, col int, name string) (int, int, bool) {
	switch name {
	case "inner-word":
		return runRange(line, col)
	case "around-word":
		return aWordRange(line, col)
	case "inner-dquote":
		return quoteRange(line, col, '"', true)
	case "around-dquote":
		return quoteRange(line, col, '"', false)
	case "inner-squote":
		return quoteRange(line, col, '\'', true)
	case "around-squote":
		return quoteRange(line, col, '\'', false)
	case "inner-btick":
		return quoteRange(line, col, '`', true)
	case "around-btick":
		return quoteRange(line, col, '`', false)
	case "inner-paren":
		return pairRange(line, col, '(', ')', true)
	case "around-paren":
		return pairRange(line, col, '(', ')', false)
	case "inner-brace":
		return pairRange(line, col, '{', '}', true)
	case "around-brace":
		return pairRange(line, col, '{', '}', false)
	case "inner-bracket":
		return pairRange(line, col, '[', ']', true)
	case "around-bracket":
		return pairRange(line, col, '[', ']', false)
	case "inner-angle":
		return pairRange(line, col, '<', '>', true)
	case "around-angle":
		return pairRange(line, col, '<', '>', false)
	}
	return 0, 0, false
}

// runRange returns the inclusive span of the maximal run of same-class runes
// under the cursor (vim's "inner word").
func runRange(line []rune, col int) (int, int, bool) {
	if len(line) == 0 {
		return 0, 0, false
	}
	col = clamp(col, 0, len(line)-1)
	cls := ClassOf(line[col])
	s, e := col, col
	for s > 0 && ClassOf(line[s-1]) == cls {
		s--
	}
	for e < len(line)-1 && ClassOf(line[e+1]) == cls {
		e++
	}
	return s, e, true
}

// aWordRange is "around word": the word plus its trailing whitespace, or its
// leading whitespace when there is no trailing whitespace.
func aWordRange(line []rune, col int) (int, int, bool) {
	s, e, ok := runRange(line, col)
	if !ok {
		return 0, 0, false
	}
	if ClassOf(line[clamp(col, 0, len(line)-1)]) == ClassSpace {
		return s, e, true
	}
	ee := e
	for ee < len(line)-1 && ClassOf(line[ee+1]) == ClassSpace {
		ee++
	}
	if ee > e {
		return s, ee, true
	}
	ss := s
	for ss > 0 && ClassOf(line[ss-1]) == ClassSpace {
		ss--
	}
	return ss, e, true
}

// quoteRange finds the quote pair (using rune q) that contains or follows the
// cursor on the line.
func quoteRange(line []rune, col int, q rune, inner bool) (int, int, bool) {
	var idx []int
	for i, r := range line {
		if r == q {
			idx = append(idx, i)
		}
	}
	for k := 0; k+1 < len(idx); k += 2 {
		qs, qe := idx[k], idx[k+1]
		if col <= qe {
			if !inner {
				return qs, qe, true
			}
			if qe-qs <= 1 {
				return 0, 0, false // empty "" has no inner range
			}
			return qs + 1, qe - 1, true
		}
	}
	return 0, 0, false
}

// pairRange finds the bracket pair to act on: the innermost pair surrounding the
// cursor, or — if the cursor is before any pair — the first pair that opens at or
// after the cursor on the line (a forgiving, common-case behavior).
func pairRange(line []rune, col int, open, close rune, inner bool) (int, int, bool) {
	bestS, bestE, found := -1, -1, false  // innermost pair containing col
	fwdS, fwdE, fwdFound := -1, -1, false // leftmost pair opening at/after col
	var stack []int
	for i, r := range line {
		switch r {
		case open:
			stack = append(stack, i)
		case close:
			if len(stack) == 0 {
				continue
			}
			s := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			e := i
			if s <= col && col <= e {
				if !found || (s >= bestS && e <= bestE) {
					bestS, bestE, found = s, e, true
				}
			}
			if s >= col && (!fwdFound || s < fwdS) {
				fwdS, fwdE, fwdFound = s, e, true
			}
		}
	}
	s, e := bestS, bestE
	switch {
	case found:
	case fwdFound:
		s, e = fwdS, fwdE
	default:
		return 0, 0, false
	}
	if inner {
		if e-s <= 1 {
			return 0, 0, false
		}
		return s + 1, e - 1, true
	}
	return s, e, true
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
