package tideui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Tabs come from the slots that were filled in, not from the first N slots.
func TestTabbedSkipsEmptyMiddlePane(t *testing.T) {
	renderer := NewRenderer(CatppuccinMocha, StyleOptions{})
	for _, focusThird := range []bool{true, false} {
		view := ansi.Strip(renderer.Render(Layout{
			Width: 40, Height: 5, Mode: Tabbed,
			Panes: [3]Pane{{Title: "ONE", Content: "first"}, {}, {Title: "THREE", Content: "third", Focused: focusThird}},
		}))
		tabs, body, _ := strings.Cut(view, "\n")
		if !strings.Contains(tabs, "ONE") || !strings.Contains(tabs, "THREE") {
			t.Fatalf("tab bar = %q, want both tabs", tabs)
		}
		want := "first"
		if focusThird {
			want = "third"
		}
		if !strings.Contains(body, want) {
			t.Errorf("body = %q, want %q", body, want)
		}
	}
}
