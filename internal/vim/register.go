package vim

// Register is one register's stored text and whether it was yanked linewise.
type Register struct {
	Text     string
	Linewise bool
}

// Registers holds vim's unnamed register plus the named registers "a-"z, and the
// register currently armed by a `"x` prefix. It stores plain strings, so it is
// independent of any buffer shape and reusable by every vim-like input.
type Registers struct {
	unnamed Register
	named   map[rune]Register
	active  rune
}

// Arm selects the register the next Yank/Read will use (the `"x` prefix).
func (r *Registers) Arm(name rune) { r.active = name }

// Yank stores text in the armed register (if any) and always refreshes the
// unnamed register, as vim does, then clears the armed selection.
func (r *Registers) Yank(text string, linewise bool) {
	if r.active != 0 {
		if r.named == nil {
			r.named = map[rune]Register{}
		}
		r.named[r.active] = Register{Text: text, Linewise: linewise}
	}
	r.unnamed = Register{Text: text, Linewise: linewise}
	r.active = 0
}

// Read returns the text/linewise flag to paste — from the armed register when
// set, else the unnamed register — and clears the armed selection.
func (r *Registers) Read() (string, bool) {
	if r.active != 0 {
		reg := r.named[r.active]
		r.active = 0
		return reg.Text, reg.Linewise
	}
	return r.unnamed.Text, r.unnamed.Linewise
}
