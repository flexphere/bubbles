# vhs tape for the textinput showcase GIF.
#   regenerate:  vhs docs/textinput.tape   (from the repo root)
# Drives examples/input: word motions, a text-object change + INSERT, an
# uppercase text-object operator, then undo peeling the changes back.

Output docs/textinput.gif

Set Shell "bash"
Set FontSize 20
Set Width 1100
Set Height 420
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 90ms

Hide
Type "go build -o /tmp/bubbles-input ./examples/input && BUBBLES_ALTSCREEN=1 /tmp/bubbles-input"
Enter
Sleep 3s
Show

Sleep 1.4s

# Word motions out to "brown".
Type "w"
Sleep 500ms
Type "w"
Sleep 700ms

# Text object: change inner word "brown" -> "amazing".
Type "ciw"
Sleep 500ms
Type "amazing"
Sleep 700ms
Escape
Sleep 1.1s

# Case operator on a text object: uppercase the word.
Type "gUiw"
Sleep 1.2s

# Undo peels back the case change, then the word change.
Type "u"
Sleep 1.1s
Type "u"
Sleep 1.5s
