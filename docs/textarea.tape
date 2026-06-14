# vhs tape for the textarea showcase GIF.
#   regenerate:  vhs docs/textarea.tape   (from the repo root)
# Drives examples/demo through a short vim editing story: motions, a text
# object + INSERT, a VISUAL LINE delete, undo, then yank/paste.

Output docs/textarea.gif

Set Shell "bash"
Set FontSize 20
Set Width 1100
Set Height 720
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 90ms

# Build hidden so the compile step never reaches the frame, then run the binary
# (instant startup keeps the recording deterministic).
Hide
Type "go build -o /tmp/bubbles-demo ./examples/demo && BUBBLES_ALTSCREEN=1 /tmp/bubbles-demo"
Enter
Sleep 3s
Show

Sleep 1.5s

# NORMAL motions: hop word by word to "brown".
Type "w"
Sleep 500ms
Type "w"
Sleep 700ms

# Text object + INSERT: change inner word "brown" -> "amazing".
Type "ciw"
Sleep 500ms
Type "amazing"
Sleep 700ms
Escape
Sleep 1.2s

# VISUAL LINE: drop to the next line, select it, delete it.
Type "j"
Sleep 500ms
Type "V"
Sleep 800ms
Type "d"
Sleep 1.2s

# Undo brings the line right back.
Type "u"
Sleep 1.4s

# Yank the top line and paste a copy below it.
Type "gg"
Sleep 400ms
Type "yy"
Sleep 500ms
Type "p"
Sleep 1.6s

Sleep 1.5s
