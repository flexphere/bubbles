package textarea

// yankInto stores text in the active register (named if `"x` armed it, else the
// unnamed register), refreshing the unnamed register as vim does.
func (m *Model) yankInto(text string, linewise bool) { m.regs.Yank(text, linewise) }

// readRegister returns the text/linewise flag to paste from the active register.
func (m *Model) readRegister() (string, bool) { return m.regs.Read() }
