# keycaps

A tiny [bubbletea](https://github.com/charmbracelet/bubbletea) component that
echoes recently pressed keys as a row of little caps — handy for screencasts,
demos and teaching, so viewers can see which keys drive what they're watching.
It labels the GIFs throughout this collection.

Part of the [bubbles](../README.md) collection.

![keycaps demo](../docs/keycaps.gif)

It is a passive display: feed it every key your program sees and render it
wherever you like. The model is a value type (bubbletea convention), so `Push`
returns an updated copy rather than mutating in place.

## Usage

```go
import "github.com/flexphere/bubbles/keycaps"

caps := keycaps.New()

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		m.caps = m.caps.Push(k)
	}
	// …
}

func (m model) View() string {
	return m.caps.View() // e.g. "keys  c  i  w  a  m  …"
}
```

## API

| Symbol                                  | Purpose                                              |
| --------------------------------------- | ---------------------------------------------------- |
| `New() Model`                           | a Model with sensible defaults                       |
| `(Model) Push(tea.KeyMsg) Model`        | record a key, returns an updated copy (non-mutating) |
| `(Model) View() string`                 | render the label + caps                              |
| `(Model) Clear() Model`                 | forget the remembered keys                           |
| `(Model) Keys() []string`               | the current key labels, oldest first                 |
| `Label(tea.KeyMsg) string`              | compact name for a key (`esc`, `ctrl+r`, `space`, …) |

Exported fields theme the row: `Max` (window size, default `DefaultMax` = 14),
`Label` (prefix text, empty hides it), `LabelStyle` and `CapStyle`
(`lipgloss.Style`). The zero value is usable; `New` just fills in the defaults.

## Try it

```
go run ./examples/caps   # type anything and watch the caps appear
```

The GIF above is recorded from this example with
[vhs](https://github.com/charmbracelet/vhs) (`make gif`).
