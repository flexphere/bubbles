package vim

// Mode is the active editing mode, mirroring vim's modes. It is shared by the
// input components so a single mode indicator (see the modeline package) can
// render any of them. Single-line components simply never enter ModeVisualLine.
type Mode int

const (
	// ModeNormal is vim NORMAL mode: keys drive motions and operators.
	ModeNormal Mode = iota
	// ModeInsert is vim INSERT mode: keys edit text directly.
	ModeInsert
	// ModeVisual is vim VISUAL (charwise) mode: motions extend a selection.
	ModeVisual
	// ModeVisualLine is vim VISUAL LINE mode: the selection spans whole lines.
	ModeVisualLine
)

// String returns the upper-case mode label shown in a status line.
func (m Mode) String() string {
	switch m {
	case ModeInsert:
		return "INSERT"
	case ModeVisual:
		return "VISUAL"
	case ModeVisualLine:
		return "VISUAL LINE"
	case ModeNormal:
		return "NORMAL"
	default:
		return "UNKNOWN"
	}
}

// Visual reports whether the mode is a visual (selection) mode.
func (m Mode) Visual() bool { return m == ModeVisual || m == ModeVisualLine }
