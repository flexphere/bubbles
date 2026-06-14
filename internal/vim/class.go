// Package vim holds buffer-agnostic primitives shared by the vim-like input
// components in this module (textarea today; textinput and friends later).
// Anything that depends on a specific buffer shape stays in the component.
package vim

import "unicode"

// Class groups runes the way vim's word motions do: a "word" is a maximal run
// of word characters (letters, digits, underscore) or a maximal run of other
// punctuation, with whitespace separating them.
type Class int

const (
	// ClassSpace is whitespace (and the virtual end-of-line slot).
	ClassSpace Class = iota
	// ClassWord is a letter, digit, or underscore.
	ClassWord
	// ClassPunct is any other non-space rune.
	ClassPunct
)

// ClassOf returns the word-motion class of r.
func ClassOf(r rune) Class {
	switch {
	case unicode.IsSpace(r):
		return ClassSpace
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return ClassWord
	default:
		return ClassPunct
	}
}
