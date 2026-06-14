package vim

import "unicode"

// ToggleCase swaps the case of a letter, leaving other runes unchanged.
func ToggleCase(r rune) rune {
	switch {
	case unicode.IsUpper(r):
		return unicode.ToLower(r)
	case unicode.IsLower(r):
		return unicode.ToUpper(r)
	default:
		return r
	}
}

// IsRegisterName reports whether r is a valid register name (a-z, A-Z, 0-9).
func IsRegisterName(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}
