package tideui

import (
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
)

func TestHelpCategorySettingsHighlight(t *testing.T) {
	r := NewRenderer(CatppuccinMocha, StyleOptions{})
	for _, focused := range []bool{true, false} {
		row := ansi.Strip(r.renderHelpCategory("People", true, focused, 24))
		if !strings.Contains(row, "PEOPLE") {
			t.Fatal(row)
		}
		if strings.Contains(row, "▌") != focused {
			t.Fatal("focus rail", row)
		}
		if ansi.StringWidth(row) != 24 {
			t.Fatal("width", row)
		}
	}
	row := ansi.Strip(r.renderHelpCategory("People", false, false, 24))
	if !strings.Contains(row, "People") || strings.Contains(row, "▌") {
		t.Fatal(row)
	}
}
