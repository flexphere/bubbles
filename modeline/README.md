# modeline

A tiny [bubbletea](https://github.com/charmbracelet/bubbletea) helper that
renders a vim-style mode indicator — `-- NORMAL --`, `-- INSERT --`,
`-- VISUAL --`, `-- VISUAL LINE --` — bold and colour-coded per mode. It is the
one place the collection's modal components format their mode label, so they all
look the same. You can see it at the bottom-left of the
[textarea](../textarea/README.md) and [textinput](../textinput/README.md) demos.

Part of the [bubbles](../README.md) collection.

## Usage

The components share a single `Mode` type (re-exported here), so you pass a
component's `Mode()` straight in:

```go
import "github.com/flexphere/bubbles/modeline"

// stateless, default styling:
s := modeline.Render(ti.Mode()) // "-- INSERT --"

// or a themeable Model:
ml := modeline.New()
ml.Styles[modeline.ModeInsert] = ml.Styles[modeline.ModeInsert].Foreground(lipgloss.Color("204"))
s = ml.Render(ti.Mode())
```

`textarea` draws this itself (toggle with its `ShowMode` field); `textinput`
leaves it to the host — its example renders `modeline.Render(ti.Mode())` under
the field.

## API

| Symbol                              | Purpose                                          |
| ----------------------------------- | ------------------------------------------------ |
| `Render(Mode) string`               | default-styled indicator (stateless shortcut)    |
| `New() Model`                       | a Model with a themeable copy of the defaults    |
| `(Model) Render(Mode) string`       | indicator using the Model's `Styles`             |
| `Mode`, `ModeNormal` … `ModeVisualLine` | the shared mode enum, re-exported            |

`Model.Styles` maps each `Mode` to a `lipgloss.Style`; missing entries fall back
to the package default (bold; blue NORMAL, green INSERT, magenta VISUAL).
