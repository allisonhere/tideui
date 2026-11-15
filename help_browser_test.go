package tideui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func helpKey(h HelpBrowser, k string) HelpBrowser {
	var close bool
	h, _, close = h.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)})
	_ = close
	return h
}
func TestHelpBrowserNavigationAndSearch(t *testing.T) {
	h := NewHelpBrowser([]HelpSection{{Name: "Global", Entries: []HelpEntry{{Key: "q", Description: "Quit"}}}, {Name: "People", Entries: []HelpEntry{{Key: "n", Description: "Add person"}}}})
	h = helpKey(h, "j")
	if h.Category != 1 {
		t.Fatal(h.Category)
	}
	h = helpKey(h, "l")
	h = helpKey(h, "j")
	if h.Category != 1 || !h.Right {
		t.Fatal("scroll changed category")
	}
	h = helpKey(h, "/")
	h = helpKey(h, "person")
	if len(h.Filtered()) != 1 {
		t.Fatal("search")
	}
	h, _, _ = h.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if h.Searching || h.Input.Value() == "" {
		t.Fatal("enter")
	}
	var close bool
	h, _, close = h.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if close || h.Input.Value() != "" {
		t.Fatal("first escape")
	}
	_, _, close = h.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if !close {
		t.Fatal("second escape")
	}
}
func TestHelpBrowserOverlay(t *testing.T) {
	h := NewHelpBrowser([]HelpSection{{Name: "Global", Entries: []HelpEntry{{Key: "q", Description: strings.Repeat("long text ", 12)}}}})
	r := NewRenderer(CatppuccinMocha, StyleOptions{})
	for _, size := range [][2]int{{120, 40}, {64, 24}, {20, 10}} {
		o := h.Overlay(r, size[0], size[1])
		_ = o
		_, _, right, _ := HelpGeometry(size[0], size[1])
		if right < 1 {
			t.Fatal("invalid width")
		}
	}
	_ = ansi.Strip
}
