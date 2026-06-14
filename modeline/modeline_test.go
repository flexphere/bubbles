package modeline

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/flexphere/bubbles/internal/vim"
)

func TestRenderLabels(t *testing.T) {
	cases := []struct {
		mode vim.Mode
		want string
	}{
		{vim.ModeNormal, "-- NORMAL --"},
		{vim.ModeInsert, "-- INSERT --"},
		{vim.ModeVisual, "-- VISUAL --"},
		{vim.ModeVisualLine, "-- VISUAL LINE --"},
	}
	for _, c := range cases {
		if got := Render(c.mode); !strings.Contains(got, c.want) {
			t.Fatalf("Render(%v) = %q, want it to contain %q", c.mode, got, c.want)
		}
	}
}

func TestModelRenderMatchesPackage(t *testing.T) {
	// New uses a copy of the defaults, so it must match the stateless Render.
	if New().Render(vim.ModeInsert) != Render(vim.ModeInsert) {
		t.Fatal("New().Render and package Render disagree on default styling")
	}
}

func TestThemingIsIsolated(t *testing.T) {
	// Compare style properties, not rendered strings: `go test` has no TTY, so
	// lipgloss strips colours and a styled vs unstyled render look identical.
	m := New()
	m.Styles[vim.ModeNormal] = lipgloss.NewStyle() // unstyled override
	if m.Styles[vim.ModeNormal].GetForeground() == defaultStyles[vim.ModeNormal].GetForeground() {
		t.Fatal("override did not take effect on the themed Model")
	}
	if New().Styles[vim.ModeNormal].GetForeground() != defaultStyles[vim.ModeNormal].GetForeground() {
		t.Fatal("New() did not isolate its styles from the package defaults")
	}
}

func TestMissingStyleFallsBack(t *testing.T) {
	m := Model{Styles: map[vim.Mode]lipgloss.Style{}} // no entries
	if !strings.Contains(m.Render(vim.ModeVisual), "-- VISUAL --") {
		t.Fatalf("missing style should fall back to the default label, got %q", m.Render(vim.ModeVisual))
	}
}
