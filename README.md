# bubbles

A collection of **vim-like components** for
[bubbletea](https://github.com/charmbracelet/bubbletea). The vim grammar —
motions, operators, counts, modes — is parsed by
[keyvind](https://github.com/flexphere/keyvind) via its `teakit` bubbletea
adapter; each component owns its buffer and rendering, so selections and search
matches can be highlighted directly. This mirrors keyvind's design principle:
*the library is a parser, not an editor.*

![textarea demo](docs/textarea.gif)

## Components

Each component has its own README with a demo, the full keymap and usage:

| Component | What it is |
| --------- | ---------- |
| **[textarea](textarea/README.md)** (`github.com/flexphere/bubbles/textarea`) | a modal, vim-like **multi-line** text area — NORMAL / INSERT / VISUAL / VISUAL LINE, text objects, registers, `/` regex search, marks, dot-repeat, viewport commands |
| **[textinput](textinput/README.md)** (`github.com/flexphere/bubbles/textinput`) | a modal, vim-like **single-line** input — charwise motions/operators, text objects, case operators, `f`/`t` search, registers, undo/redo, dot-repeat, horizontal scrolling |
| **[keycaps](keycaps/README.md)** (`github.com/flexphere/bubbles/keycaps`) | a small companion overlay that echoes recently pressed keys as caps; handy for screencasts, demos and teaching |
| **[modeline](modeline/README.md)** (`github.com/flexphere/bubbles/modeline`) | a vim-style mode indicator (`-- INSERT --`) shared by the modal components, themeable per mode |

## Install

```
go get github.com/flexphere/bubbles
```

Then import the component you want, e.g.
`import "github.com/flexphere/bubbles/textarea"`. See each component's README
for usage; in short, propagate the `tea.Cmd` returned by `Update` so keyvind's
ambiguity timeout (e.g. `g` vs `gg`) can resolve.

## Examples

```
go run ./examples/demo    # textarea on its own + a Submit button
go run ./examples/input   # textinput on its own
go run ./examples/caps    # the keycaps overlay
go run ./examples/form    # a textinput + textarea form (both components)
```

`tab` / `shift+tab` cycle focus where applicable; `i` enters INSERT, `esc`
returns to NORMAL; `ctrl+c` quits. The demo GIFs are recorded from these
examples with [vhs](https://github.com/charmbracelet/vhs); the tapes live in
`docs/` and regenerate with `make gif` (the examples honour `BUBBLES_ALTSCREEN=1`
for a clean full-screen recording).

## Development

```
make all    # fmt-check + vet + lint + test — local quality gate
make test   # go test ./...
make run    # run the demo
make cover  # total coverage
make gif    # regenerate the per-component demo GIFs (needs vhs)
```

`make lint` runs golangci-lint **v2** (config in `.golangci.yml`); it is skipped
locally when a v2 binary is absent, and enforced in CI (GitHub Actions runs
test + vet + gofmt + golangci-lint). Enable the pre-commit hook with
`git config core.hooksPath .githooks`. See `CLAUDE.md` for the invariants.
