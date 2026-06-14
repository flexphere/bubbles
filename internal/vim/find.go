package vim

// Character-search (f/t/F/T) kinds, shared by every line-oriented input.
const (
	FindFwd  = "find-fwd"
	FindBack = "find-back"
	TillFwd  = "till-fwd"
	TillBack = "till-back"
)

// IsFindKind reports whether name is one of the character-search motions.
func IsFindKind(name string) bool {
	switch name {
	case FindFwd, FindBack, TillFwd, TillBack:
		return true
	}
	return false
}

// FindChar returns the column of the count-th occurrence of ch within line in
// the search direction implied by kind, starting from col, or -1 if not found.
func FindChar(line []rune, col int, ch rune, kind string, count int) int {
	forward := kind == FindFwd || kind == TillFwd
	pos := col
	for n := 0; n < count; n++ {
		np := -1
		if forward {
			for i := pos + 1; i < len(line); i++ {
				if line[i] == ch {
					np = i
					break
				}
			}
		} else {
			for i := pos - 1; i >= 0; i-- {
				if line[i] == ch {
					np = i
					break
				}
			}
		}
		if np < 0 {
			return -1
		}
		pos = np
	}
	return pos
}

// FindLanding maps a matched position to the bare-motion cursor landing: f/F
// land on the char, t/T stop one cell short.
func FindLanding(kind string, p int) int {
	switch kind {
	case TillFwd:
		return p - 1
	case TillBack:
		return p + 1
	default:
		return p
	}
}

// ReverseFindKind flips a search direction (for the `,` repeat).
func ReverseFindKind(kind string) string {
	switch kind {
	case FindFwd:
		return FindBack
	case FindBack:
		return FindFwd
	case TillFwd:
		return TillBack
	case TillBack:
		return TillFwd
	}
	return kind
}
