# textarea

A modal, **vim-like multi-line text area** for
[bubbletea](https://github.com/charmbracelet/bubbletea) — built from scratch
(not a wrapper around charmbracelet's `bubbles/textarea`) with **NORMAL /
INSERT / VISUAL / VISUAL LINE** modes.

Part of the [bubbles](../README.md) collection. The vim grammar is parsed by
[keyvind](https://github.com/flexphere/keyvind); this package owns its buffer
and rendering, so selections and search matches are highlighted directly.

![textarea demo](../docs/textarea.gif)

> `ciw` to change a word, `V`/`d` to delete a line, `u` to undo, `yy`/`p` to
> duplicate it — all the muscle memory, inside a bubbletea component.

```
keyvind  →  resolves keys like "3dw" into a structured Command
component →  applies the Command to its buffer and renders the result
```

This mirrors keyvind's design principle: *the library is a parser, not an editor.*

## Modes

| Mode          | Enter with        | Behavior                                            |
| ------------- | ----------------- | --------------------------------------------------- |
| `NORMAL`      | `esc`             | keys drive motions / operators                      |
| `INSERT`      | `i a A I o O`     | keys edit text; `esc` → NORMAL                      |
| `VISUAL`      | `v`               | motions extend a charwise selection                 |
| `VISUAL LINE` | `V`               | the selection spans whole lines                     |

## Keybindings

```
Motions      h l j k 0 $ ^ w b e gg G        (count-aware, e.g. 3w, d2j)
             f<c> F<c> t<c> T<c>  ; ,       character search + repeat (dfx, ctx…)
Insert       i a A I o O
Edit         x  r<char>  ~  D  dd dw d$ d0 cc cw  yy yw  p P
Case         ~ (char)   gU gu g~ {motion}     upper / lower / toggle (gUiw, gu$, gUgU)
             visual u U ~                     lower / upper / toggle selection
Indent       >> <<  >j >G  visual > <         shift by ShiftWidth (default 2)
Join         J  gJ  visual J                  join lines (gJ: no space)
Registers    "<a-z> before y/d/c/p           e.g. "ayy  "ap
Search       /re<CR>  ?re<CR>  n N           regex search (RE2, matches highlighted) + repeat
Marks        m{x}   `{x}  '{x}   gv           set mark / jump exact / jump line / restore selection
Word/bracket * #   %                          search word under cursor / jump to match
Viewport     zz zt zb  H M L  ctrl+d ctrl+u   recenter / screen top-mid-bottom / half-page
             (long lines scroll horizontally to keep the cursor in view)
Repeat       .                               repeat last change
Undo/redo    u   ctrl+r
Text objects iw aw  i" a"  i' a'  i` a`  i( a(  i{ a{  i[ a[  i< a>
             after an operator (diw, ci", da() and in visual (viw, vi")
Visual       v V   then: motions extend, d/x/y/c act on selection, o swaps ends
```

Yank (`y`, `yy`, visual `y`) and paste (`p`, `P`) share a single unnamed
register. Undo (`u`) / redo (`ctrl+r`) work at vim-like granularity: an entire
insert session (`i`…`esc`) is one undo unit, as is each normal-mode edit.

Operators (`d`, `c`, `y`) compose with motions (`dw`, `c$`, `y2j`) and double for
linewise edits (`dd`, `cc`, `yy`). vim's `cw`-acts-like-`ce` special case is honored.

## Usage

```go
import "github.com/flexphere/bubbles/textarea"

ta := textarea.New()
ta.SetSize(50, 8)
ta.ShowLineNumbers = true
ta.SetValue("hello\nworld")
ta.Focus()

// in your bubbletea Update:
var cmd tea.Cmd
ta, cmd = ta.Update(msg) // return cmd so keyvind's ambiguity timeout can fire
```

The returned `tea.Cmd` must be propagated from your `Update` so the matcher's
ambiguity timeout (e.g. `g` vs `gg`) can resolve. A vim-style mode indicator is
drawn at the bottom-left (toggle with `ShowMode`); `/`/`?` regex search shows a
prompt there and highlights matches (toggle with `HlSearch`).

## Try it

```
go run ./examples/demo   # the textarea on its own + a Submit button
```

The GIF above is recorded from this example with
[vhs](https://github.com/charmbracelet/vhs) (`make gif`; the example honours
`BUBBLES_ALTSCREEN=1` for a clean full-screen recording).

## Scope

Charwise operators (`dw`, `c$`, …) and text objects (`diw`, `ci"`, …) operate
within the cursor line; multi-line linewise operators (`dd`, `dj`, `V`+motion)
are supported. Operator ranges are otherwise single-line — see the source for
the exact scope.
