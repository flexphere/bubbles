package textarea

import "github.com/flexphere/bubbles/internal/vim"

// selectTextObject sets the VISUAL selection to the named object around the
// cursor (used by viw / vi" / …), via the shared engine.
func (m *Model) selectTextObject(name string) {
	vim.SelectTextObject(charBuf{m}, name)
}

// operateTextObject applies a normal-mode operator (diw / ci" / yi( / gUiw…) to
// the named object on the cursor line, via the shared engine.
func (m *Model) operateTextObject(opName, objName string) {
	vim.OperateTextObject(charBuf{m}, opName, objName)
}
