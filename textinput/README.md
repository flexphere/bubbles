# textinput

A modal, **vim-like single-line input** for
[bubbletea](https://github.com/charmbracelet/bubbletea) — the single-line
sibling of [`textarea`](../textarea/README.md). Charwise motions, operators and
editing, with horizontal scrolling for long values.

Part of the [bubbles](../README.md) collection. The vim grammar is parsed by
[keyvind](https://github.com/flexphere/keyvind); this package owns its buffer
and rendering.

![textinput demo](../docs/textinput.gif)

> `w` to hop a word, `cw` to change it, `A` to append, `u` to undo — vim in a
> one-line field.

## Modes

| Mode     | Enter with    | Behavior                              |
| -------- | ------------- | ------------------------------------- |
| `NORMAL` | `esc`         | keys drive motions / operators        |
| `INSERT` | `i a A I`     | keys edit text; `esc` → NORMAL        |
| `VISUAL` | `v`           | motions extend a charwise selection   |

(Single-line, so there is no VISUAL LINE.)

## Keybindings

```
Motions      h l 0 $ ^ w b e               (count-aware, e.g. 3w, d2w)
             f<c> F<c> t<c> T<c>  ; ,       character search + repeat (dfx, ctx…)
Insert       i a A I
Edit         x  r<char>  ~  D  C  cw c$ dw d$  yw  p P
Operators    d c y  + motion  (dw, c$, y0); doubled dd/cc/yy act on the whole field
Case         gU gu g~ {motion}              upper / lower / toggle (gUiw, gu$, gUgU)
             visual u U ~                   lower / upper / toggle selection
Registers    "<a-z> before y/d/c/p          e.g. "ay$  "ap
Repeat       .                              repeat last change
Undo/redo    u   ctrl+r
Text objects iw aw  i" a"  i' a'  i` a`  i( a(  i{ a{  i[ a[  i< a>
             after an operator (diw, ci", da() and in visual (viw, vi")
Visual       v   then: motions extend, d/x/y/c act, o swaps ends, r replaces
```

vim's `cw`-acts-like-`ce` special case is honored. Yank/paste share a single
unnamed register (plus named registers `"a`–`"z`). Undo granularity is vim-like:
an insert session (`i`…`esc`) is one unit, as is each normal-mode edit.

## Usage

```go
import "github.com/flexphere/bubbles/textinput"

ti := textinput.New()
ti.SetWidth(40)
ti.SetValue("the quick brown fox")
ti.Focus()

// in your bubbletea Update:
var cmd tea.Cmd
ti, cmd = ti.Update(msg) // return cmd so keyvind's ambiguity timeout can fire
```

The returned `tea.Cmd` must be propagated from your `Update` so the matcher's
ambiguity timeout can resolve. Long values scroll horizontally to keep the
cursor in view. The component does not draw a mode indicator itself — pass
`Mode()` to the [modeline](../modeline/README.md) helper (as the example does)
or render it however you like.

## Try it

```
go run ./examples/input   # the textinput on its own
go run ./examples/form    # a textinput + textarea form (both components)
```

The GIF above is recorded from `examples/input` with
[vhs](https://github.com/charmbracelet/vhs) (`make gif`; the example honours
`BUBBLES_ALTSCREEN=1` for a clean full-screen recording).

## Scope

Everything that makes sense on a single line is shared with
[`textarea`](../textarea/README.md): motions, operators, text objects, case
operators, registers, undo/redo and dot-repeat. The input intentionally omits
the inherently multi-line or low-value-for-one-field commands: no `j`/`k`/`gg`/`G`,
`o`/`O`, `J`, VISUAL LINE, viewport (`zz`/`H`/`ctrl+d`…), and — for now — `/`
search and marks.
