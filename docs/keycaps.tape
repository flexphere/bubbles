# vhs tape for the keycaps showcase GIF.
#   regenerate:  vhs docs/keycaps.tape   (from the repo root)
# Drives examples/caps: type some keys, including the special ones (space, esc,
# tab, ctrl+r), to show how each is captioned.

Output docs/keycaps.gif

Set Shell "bash"
Set FontSize 20
Set Width 1100
Set Height 320
Set Padding 24
Set Theme "Catppuccin Mocha"
Set TypingSpeed 140ms

Hide
Type "go build -o /tmp/bubbles-caps ./examples/caps && BUBBLES_ALTSCREEN=1 /tmp/bubbles-caps"
Enter
Sleep 3s
Show

Sleep 1.2s

Type "vim"
Sleep 500ms
Space
Sleep 400ms
Type "keys"
Sleep 700ms
Escape
Sleep 500ms
Tab
Sleep 500ms
Ctrl+R
Sleep 500ms
Backspace
Sleep 1.4s
