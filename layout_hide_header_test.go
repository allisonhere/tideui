package tideui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// A pane with HideHeader draws no header row and gives its content the row, so
// the box is the same size and holds one more line of content.
func TestHideHeaderGivesTheRowToTheContent(t *testing.T) {
	renderer := NewRenderer(CatppuccinMocha, StyleOptions{})
	content := strings.TrimSuffix(strings.Repeat("row\n", 30), "\n")
	render := func(hide bool) string {
		return renderer.Render(Layout{
			Width: 72, Height: 20, Mode: SidebarOnly,
			Panes: [3]Pane{
				{Title: "Sidebar", Content: content, Focused: true, HideHeader: hide},
				{Title: "Detail", Content: content, HideHeader: hide},
			},
			Status: &StatusBar{Left: "ready"},
		})
	}
	shown, hidden := render(false), render(true)
	assertDimensions(t, shown, 72, 20)
	assertDimensions(t, hidden, 72, 20)
	if !strings.Contains(ansi.Strip(shown), "Sidebar") {
		t.Fatal("the header was not drawn by default")
	}
	if strings.Contains(ansi.Strip(hidden), "Sidebar") || strings.Contains(ansi.Strip(hidden), "Detail") {
		t.Fatalf("a hidden header was drawn:\n%s", ansi.Strip(hidden))
	}
	count := func(view string) int { return strings.Count(ansi.Strip(view), "row") }
	if got, want := count(hidden), count(shown)+2; got != want { // one more row in each of two panes
		t.Errorf("hidden header shows %d content rows, want %d", got, want)
	}
}
