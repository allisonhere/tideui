package tideui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// A host that never sets Width and Height can still reach the last entry, and
// scrolling back up responds at once after the window grows.
func TestHelpBrowserScrollsToTheEndAtTheDrawnSize(t *testing.T) {
	entries := make([]HelpEntry, 25)
	for i := range entries {
		entries[i] = HelpEntry{Key: "k", Description: fmt.Sprintf("entry%02d", i)}
	}
	renderer := NewRenderer(CatppuccinMocha, StyleOptions{})
	h := NewHelpBrowser([]HelpSection{{Name: "S", Entries: entries}})
	h.Right = true
	draw := func(height int) string { return ansi.Strip(h.Overlay(renderer, 80, height).Content) }
	press := func(key tea.KeyType) { h, _, _ = h.Update(tea.KeyMsg{Type: key}) }

	draw(20)
	for range 100 {
		press(tea.KeyDown)
	}
	if !strings.Contains(draw(20), "entry24") {
		t.Fatalf("last entry unreachable at scroll %d:\n%s", h.Scroll, draw(20))
	}

	draw(30)
	before := draw(30)
	press(tea.KeyUp)
	if draw(30) == before {
		t.Errorf("up did nothing after the window grew, scroll %d", h.Scroll)
	}
}
